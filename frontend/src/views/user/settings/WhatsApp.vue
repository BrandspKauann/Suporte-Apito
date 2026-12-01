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
			<p>Informe o número do WhatsApp que deseja conectar ao Central Suporte.</p>
			<form
				class="mt-4"
				@submit.prevent="requestCode"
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
					:loading="pair.isPending.value"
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
import {ref} from 'vue'
import {useQuery} from '@tanstack/vue-query'
import {supportWhatsAppQuery, useSupportWhatsAppPair} from '@/client/queries/supportWhatsApp'
import {isRequestContextAbort} from '@/client/requestContext'
import {useTitle} from '@/composables/useTitle'

useTitle(() => 'WhatsApp do Central Suporte')

const connection = useQuery(supportWhatsAppQuery())
const pair = useSupportWhatsAppPair()
const phone = ref('')
const code = ref('')
const feedback = ref('')

function message(error: unknown) {
	return error instanceof Error ? error.message : 'Não foi possível acessar a conexão do WhatsApp.'
}

async function refresh() {
	const result = await connection.refetch()
	if (result.data?.state === 'connected') {
		code.value = ''
		feedback.value = ''
	}
}

async function requestCode() {
	if (pair.isPending.value) return
	code.value = ''
	feedback.value = ''
	try {
		const digits = phone.value.trim().replace(/[\s()+-]/g, '')
		const result = await pair.mutateAsync(digits)
		if (result?.state === 'connected') {
			await refresh()
			return
		}
		code.value = result?.code ?? ''
		if (!code.value) feedback.value = 'O WhatsApp está preparando a conexão. Aguarde alguns segundos e solicite o código novamente.'
	} catch (error) {
		if (!isRequestContextAbort(error)) feedback.value = message(error)
	}
}
</script>
