<template>
	<Card title="WhatsApp do Central Suporte">
		<p
			v-if="connection.isPending.value"
			role="status"
		>
			Consultando a conexão…
		</p>
		<p
			v-else-if="connection.isError.value"
			role="alert"
		>
			{{ message(connection.error.value) }}
		</p>
		<p
			v-else-if="connection.data.value?.state === 'connected'"
			role="status"
		>
			WhatsApp conectado ao Central Suporte.
		</p>
		<template v-else>
			<XButton
				type="button"
				:disabled="pair.isPending.value"
				:loading="pair.isPending.value && pairingWithQr"
				@click="requestPairing(true)"
			>
				{{ qr ? 'Gerar novo QR code' : 'Gerar QR code' }}
			</XButton>
			<template v-if="qr">
				<p class="mt-4">
					No WhatsApp do celular, abra <strong>Aparelhos conectados</strong>, toque em
					<strong>Conectar um aparelho</strong> e escaneie o QR code.
				</p>
				<img
					class="mt-3"
					:src="qr"
					alt="QR code temporário para conectar seu WhatsApp"
					width="240"
					height="240"
				>
			</template>
			<p class="mt-4">
				Você também pode conectar com um código por número de telefone.
			</p>
			<form
				class="mt-4"
				@submit.prevent="requestPairing(false)"
			>
				<label
					class="label"
					for="support-whatsapp-phone"
				>Número com DDI e DDD</label>
				<input
					id="support-whatsapp-phone"
					v-model="phone"
					class="input"
					type="tel"
					inputmode="tel"
					maxlength="28"
					placeholder="+55 11 99999-9999"
					required
				>
				<XButton
					class="mt-4"
					type="submit"
					variant="secondary"
					:disabled="pair.isPending.value"
					:loading="pair.isPending.value && !pairingWithQr"
				>
					Gerar código de pareamento
				</XButton>
			</form>
			<p
				v-if="feedback"
				class="mt-3"
				role="status"
			>
				{{ feedback }}
			</p>
			<template v-if="code">
				<p class="mt-4">
					No celular, abra <strong>Aparelhos conectados</strong>, toque em
					<strong>Conectar um aparelho</strong> e escolha <strong>Conectar com número de telefone</strong>.
					Digite o código abaixo.
				</p>
				<p
					class="title is-4 mt-3"
					aria-label="Código temporário"
				>
					{{ code.slice(0, 4) }}-{{ code.slice(4) }}
				</p>
			</template>
		</template>
		<XButton
			class="mt-3"
			variant="secondary"
			:loading="connection.isFetching.value"
			@click="refresh"
		>
			Verificar conexão
		</XButton>
	</Card>
</template>

<script setup lang="ts">
import {computed, onScopeDispose, ref, watch} from 'vue'
import {useQuery} from '@tanstack/vue-query'
import {supportWhatsAppQuery, useSupportWhatsAppPair} from '@/client/queries/supportWhatsApp'
import {isRequestContextAbort} from '@/client/requestContext'
import {useTitle} from '@/composables/useTitle'

useTitle(() => 'WhatsApp do Central Suporte')

const qr = ref('')
const phone = ref('')
const code = ref('')
const feedback = ref('')
const pairingWithQr = ref(false)
const connection = useQuery(computed(() => ({
	...supportWhatsAppQuery(),
	refetchInterval: qr.value ? 4_000 : false,
})))
const pair = useSupportWhatsAppPair()
let qrTimer: ReturnType<typeof setTimeout> | undefined
let active = true

function message(error: unknown) {
	return error instanceof Error ? error.message : 'Não foi possível acessar a conexão do WhatsApp.'
}

function clearPairing() {
	clearTimeout(qrTimer)
	qr.value = ''
	code.value = ''
}

watch(() => connection.data.value?.state, state => {
	if (state === 'connected') {
		clearPairing()
		feedback.value = ''
	}
})

watch(() => connection.isError.value, failed => {
	if (failed) clearPairing()
})

onScopeDispose(() => {
	active = false
	clearPairing()
})

function refresh() {
	return connection.refetch()
}

async function requestPairing(withQr: boolean) {
	if (pair.isPending.value) return
	const digits = phone.value.trim().replace(/[\s()+-]/g, '')
	if (!withQr && !digits) {
		feedback.value = 'Informe o número com DDI e DDD.'
		return
	}
	clearPairing()
	feedback.value = ''
	pairingWithQr.value = withQr
	try {
		const result = await pair.mutateAsync(withQr ? undefined : digits)
		if (!active) return
		if (result?.state === 'connected' || connection.data.value?.state === 'connected') {
			await refresh()
			return
		}
		if (withQr) {
			const image = result?.qr
			if (!image || image.length > 256_000 || !/^data:image\/png;base64,iVBORw0KGgo[A-Za-z0-9+/]*={0,2}$/.test(image)) {
				feedback.value = 'O QR code ainda não está disponível. Aguarde alguns segundos e solicite outro.'
				return
			}
			qr.value = image
			qrTimer = setTimeout(() => {
				qr.value = ''
				feedback.value = 'O QR code expirou. Gere outro para continuar.'
			}, 30_000)
			return
		}
		code.value = result?.code ?? ''
		if (!code.value) feedback.value = 'O WhatsApp está preparando a conexão. Aguarde alguns segundos e solicite o código novamente.'
	} catch (error) {
		if (active && !isRequestContextAbort(error)) feedback.value = message(error)
	} finally {
		pair.reset()
	}
}
</script>
