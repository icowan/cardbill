/// <reference path="./types/index.d.ts" />

interface IAppOption {
  globalData: {
    store?: import('../miniprogram/stores/app').AppStore
    gateway?: import('../miniprogram/core/gateway').RuntimeFinanceGateway
    bootstrapError?: string
    runtimeReady?: Promise<void>
    authRedirecting?: boolean
    authLoginInFlight?: boolean
    pendingInviteToken?: string
  }
  initializeRuntime(apiBaseURL?: string): Promise<void>
  routeFromStore(returnTo?: string): void
  redirectToLogin(): void
}

declare namespace WechatMiniprogram {
  interface Wx {
    getPrivacySetting(option: { success?: (result: { needAuthorization: boolean }) => void; fail?: (error: { errMsg: string }) => void }): void
  }
}
