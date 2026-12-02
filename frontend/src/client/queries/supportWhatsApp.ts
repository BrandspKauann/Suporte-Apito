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
	return useMutation({
		...contextMutationOptions({
			mutationFn: async (phone: string | undefined) => (await supportWhatsappPair({
				body: phone === undefined ? {} : {phone},
			})).data,
			toastError: () => false,
		}),
		gcTime: 0,
	})
}
