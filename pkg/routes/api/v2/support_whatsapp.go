package apiv2

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image/png"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"code.vikunja.io/api/pkg/modules/auth"
	"code.vikunja.io/api/pkg/modules/humabridge"

	"github.com/danielgtaylor/huma/v2"
)

const supportWhatsAppProvider = "https://evolution.apitodemestre.com.br"
const supportWhatsAppInstance = "central-suporte-apito"
const supportWhatsAppQRPrefix = "data:image/png;base64,"

var (
	supportWhatsAppPhone  = regexp.MustCompile(`^[1-9][0-9]{7,14}$`)
	supportWhatsAppCode   = regexp.MustCompile(`^[A-Z0-9]{8}$`)
	supportWhatsAppClient = &http.Client{
		Timeout:       12 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	supportWhatsAppPairLock sync.Mutex
	supportWhatsAppLastPair time.Time
)

type supportWhatsAppPairInput struct {
	Body struct {
		Phone string `json:"phone,omitempty" maxLength:"16" doc:"International phone number with country and area codes. Omit to request a QR code."`
	}
}

type supportWhatsAppOutput struct {
	CacheControl string `header:"Cache-Control"`
	Body         struct {
		State string `json:"state" enum:"connected,disconnected,pairing"`
		Code  string `json:"code,omitempty" doc:"Temporary code displayed only after an explicit pairing request."`
		QR    string `json:"qr,omitempty" doc:"Temporary QR code as a PNG data URL, available only after requesting QR pairing."`
	}
}

type supportWhatsAppProviderResponse struct {
	Instance struct {
		State string `json:"state"`
	} `json:"instance"`
	PairingCode string `json:"pairingCode"`
	Base64      string `json:"base64"`
}

func init() {
	AddRouteRegistrar(func(api huma.API) {
		Register(api, huma.Operation{
			OperationID: "support-whatsapp-status", Method: http.MethodGet, Path: "/support/whatsapp",
			Summary:  "Consult the Central Suporte WhatsApp connection",
			Security: []map[string][]string{{"JWTKeyAuth": {}}},
		}, supportWhatsAppStatus)
		Register(api, huma.Operation{
			OperationID: "support-whatsapp-pair", Method: http.MethodPost, Path: "/support/whatsapp/pair",
			Summary: "Request a temporary WhatsApp pairing code or QR code", DefaultStatus: http.StatusOK,
			Security: []map[string][]string{{"JWTKeyAuth": {}}},
		}, supportWhatsAppPair)
	})
}

func supportWhatsAppAccess(ctx context.Context) (string, error) {
	request := humabridge.EchoContextFrom(ctx)
	if request == nil {
		return "", huma.Error401Unauthorized("Entre no Central Suporte para continuar.")
	}
	operator, _ := strconv.ParseInt(os.Getenv("APITO_WHATSAPP_OPERATOR_ID"), 10, 64)
	if operator <= 0 || auth.SessionUserIDFromContext(request) != operator {
		return "", huma.Error403Forbidden("Pareamento disponível para o responsável pelo WhatsApp do Central Suporte.")
	}
	key := os.Getenv("APITO_WHATSAPP_INSTANCE_TOKEN")
	if key == "" {
		return "", huma.Error503ServiceUnavailable("A conexão do WhatsApp do Central Suporte ainda não foi configurada.")
	}
	return key, nil
}

func supportWhatsAppProviderCall(ctx context.Context, key, path string) (result supportWhatsAppProviderResponse, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, supportWhatsAppProvider+path, nil)
	if err != nil {
		return result, err
	}
	req.Header.Set("apikey", key)
	res, err := supportWhatsAppClient.Do(req)
	if err != nil {
		return result, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return result, huma.Error502BadGateway("O serviço do WhatsApp do Central Suporte não respondeu à solicitação.")
	}
	err = json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&result)
	return result, err
}

func supportWhatsAppResponse(state, code string) *supportWhatsAppOutput {
	response := &supportWhatsAppOutput{CacheControl: "no-store"}
	response.Body.State = state
	response.Body.Code = code
	return response
}

func supportWhatsAppQRImage(value string) string {
	// Limit both the compressed payload and the number of pixels before decoding.
	encoded := strings.TrimPrefix(value, supportWhatsAppQRPrefix)
	if len(encoded) > base64.StdEncoding.EncodedLen(256<<10) {
		return ""
	}
	data, err := base64.StdEncoding.Strict().DecodeString(encoded)
	if err != nil {
		return ""
	}
	config, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width <= 0 || config.Width != config.Height || config.Width > 2048 {
		return ""
	}
	if _, err = png.Decode(bytes.NewReader(data)); err != nil {
		return ""
	}
	return supportWhatsAppQRPrefix + base64.StdEncoding.EncodeToString(data)
}

func supportWhatsAppState(ctx context.Context, key string) (string, error) {
	upstream, err := supportWhatsAppProviderCall(ctx, key, "/instance/connectionState/"+supportWhatsAppInstance)
	if err != nil {
		return "", huma.Error502BadGateway("Não foi possível consultar a conexão do WhatsApp.")
	}
	switch upstream.Instance.State {
	case "open":
		return "connected", nil
	case "connecting":
		return "pairing", nil
	case "close", "closed":
		return "disconnected", nil
	default:
		return "", huma.Error502BadGateway("O serviço retornou um estado de conexão inesperado.")
	}
}

func supportWhatsAppStatus(ctx context.Context, _ *struct{}) (*supportWhatsAppOutput, error) {
	key, err := supportWhatsAppAccess(ctx)
	if err != nil {
		return nil, err
	}
	state, err := supportWhatsAppState(ctx, key)
	if err != nil {
		return nil, err
	}
	return supportWhatsAppResponse(state, ""), nil
}

func supportWhatsAppPair(ctx context.Context, input *supportWhatsAppPairInput) (*supportWhatsAppOutput, error) {
	key, err := supportWhatsAppAccess(ctx)
	if err != nil {
		return nil, err
	}
	inputPhone := strings.TrimSpace(input.Body.Phone)
	path := "/instance/connect/" + supportWhatsAppInstance
	if inputPhone != "" {
		phone := strings.TrimPrefix(inputPhone, "+")
		if !supportWhatsAppPhone.MatchString(phone) {
			return nil, huma.Error400BadRequest("Informe o número com DDI e DDD, somente com dígitos.")
		}
		path += "?number=" + url.QueryEscape(phone)
	}
	supportWhatsAppPairLock.Lock()
	if time.Since(supportWhatsAppLastPair) < 5*time.Second {
		supportWhatsAppPairLock.Unlock()
		return nil, huma.Error429TooManyRequests("Aguarde alguns segundos antes de solicitar outro código.")
	}
	supportWhatsAppLastPair = time.Now()
	supportWhatsAppPairLock.Unlock()
	state, err := supportWhatsAppState(ctx, key)
	if err != nil {
		return nil, err
	}
	if state == "connected" {
		return supportWhatsAppResponse(state, ""), nil
	}
	result, err := supportWhatsAppProviderCall(ctx, key, path)
	if err != nil {
		return nil, huma.Error502BadGateway("Não consegui iniciar o pareamento com o WhatsApp. Tente novamente.")
	}
	if inputPhone == "" && result.Base64 == "" && result.Instance.State != "open" {
		// The initial response can precede the provider's first QR image.
		select {
		case <-ctx.Done():
		case <-time.After(1500 * time.Millisecond):
			retryContext, cancel := context.WithTimeout(ctx, 3*time.Second)
			retry, retryErr := supportWhatsAppProviderCall(retryContext, key, path)
			cancel()
			if retryErr == nil {
				result = retry
			}
		}
	}
	if result.Instance.State == "open" {
		return supportWhatsAppResponse("connected", ""), nil
	}
	if inputPhone == "" {
		response := supportWhatsAppResponse("pairing", "")
		response.Body.QR = supportWhatsAppQRImage(result.Base64)
		return response, nil
	}
	code := strings.ReplaceAll(strings.ToUpper(result.PairingCode), "-", "")
	if supportWhatsAppCode.MatchString(code) {
		return supportWhatsAppResponse("pairing", code), nil
	}
	return supportWhatsAppResponse("pairing", ""), nil
}
