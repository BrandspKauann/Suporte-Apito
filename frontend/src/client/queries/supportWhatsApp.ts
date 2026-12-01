import {queryOptions, useMutation} from '@tanstack/vue-query'
import {supportWhatsappStatus, supportWhatsappPair} from '@/client/generated'
import {contextMutationOptions} from '@/client/queries/contextMutation'

export function supportWhatsAppQuery() {
	return queryOptions({
		queryKey: ['support-whatsapp'] as const,
		queryFn: async ({signal}) => (await supportWhatsappStatus({signal})).data,
		meta: {handlesError: true},
		retry: false,
	})
}

export function useSupportWhatsAppPair() {
	return useMutation(contextMutationOptions({
		mutationFn: async (phone: string) => (await supportWhatsappPair({body: {phone}})).data,
		toastError: () => false,
	}))
}
