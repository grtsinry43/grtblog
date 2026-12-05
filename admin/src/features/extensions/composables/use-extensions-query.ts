import { useQuery, useQueryClient, type QueryClient } from '@tanstack/vue-query'
import { computed } from 'vue'

import { listExtensions } from '../api/extensions-api'

import type { ExtensionRecord } from '../model/types'

export const ADMIN_EXTENSIONS_QUERY_KEY = ['admin', 'extensions'] as const
export const ADMIN_EXTENSION_SOURCES_QUERY_KEY = ['admin', 'extension-sources'] as const
export const ADMIN_EXTENSION_CATALOG_QUERY_KEY = ['admin', 'extension-catalog'] as const
export const ADMIN_EXTENSION_UPDATE_CHECK_KEY = ['admin', 'extension-update-check'] as const

function hasQueryClient(): boolean {
  try {
    useQueryClient()
    return true
  } catch {
    return false
  }
}

export function useInstalledExtensionsQuery() {
  if (!hasQueryClient()) {
    return {
      extensions: computed(() => [] as ExtensionRecord[]),
      isLoading: computed(() => false),
      refetch: async () => undefined,
    }
  }

  const query = useQuery({
    queryKey: ADMIN_EXTENSIONS_QUERY_KEY,
    queryFn: listExtensions,
    staleTime: 60_000,
  })

  return {
    extensions: computed(() => query.data.value ?? []),
    isLoading: query.isLoading,
    refetch: query.refetch,
  }
}

export async function invalidateExtensionsQueries(queryClient: QueryClient) {
  await Promise.all([
    queryClient.invalidateQueries({ queryKey: ADMIN_EXTENSIONS_QUERY_KEY }),
    queryClient.invalidateQueries({ queryKey: ADMIN_EXTENSION_SOURCES_QUERY_KEY }),
    queryClient.invalidateQueries({ queryKey: ADMIN_EXTENSION_CATALOG_QUERY_KEY }),
  ])
}
