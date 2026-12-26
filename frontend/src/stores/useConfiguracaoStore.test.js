import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'

const { listSettings, notificarErro } = vi.hoisted(() => ({
  listSettings: vi.fn(),
  notificarErro: vi.fn()
}))

vi.mock('src/service/configuracoes', () => ({
  ListarConfiguracoes: listSettings,
  AlterarConfiguracao: vi.fn()
}))

vi.mock('src/utils/helpersNotifications', () => ({
  notificarErro,
  notificarSucesso: vi.fn()
}))

import { useConfiguracaoStore } from './useConfiguracaoStore'

describe('useConfiguracaoStore', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
  })

  it('initializes settings and applies values returned by the API', async () => {
    listSettings.mockResolvedValue({ data: [{ key: 'ignoreGroupMsg', value: 'enabled' }] })
    const store = useConfiguracaoStore()

    expect(store.settings).toBeDefined()
    await store.listarConfiguracoes()

    expect(store.settings.ignoreGroupMsg).toBe('enabled')
    expect(notificarErro).not.toHaveBeenCalled()
  })
})
