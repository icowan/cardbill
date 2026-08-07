import { action, computed, makeObservable, observable, runInAction } from 'mobx-miniprogram'
import type { FinanceGateway } from '../core/gateway'
import type { Book, Capabilities, Entitlements, Session } from '../core/types'

export class AppStore {
  session: Session | null = null
  books: Book[] = []
  currentBookId = ''
  entitlements: Entitlements | null = null
  capabilities: Capabilities | null = null
  ready = false
  requiresLogin = false
  requiresPrivacyConsent = false
  requiresOnboarding = false
  error = ''

  constructor(private readonly gateway: FinanceGateway) {
    makeObservable(this, { session: observable, books: observable, currentBookId: observable, entitlements: observable, capabilities: observable, ready: observable, requiresLogin: observable, requiresPrivacyConsent: observable, requiresOnboarding: observable, error: observable, currentBook: computed, bootstrap: action, switchBook: action })
  }

  get currentBook(): Book | null { return this.books.find(book => book.id === this.currentBookId) ?? this.books[0] ?? null }

  async bootstrap(): Promise<void> {
    const sessionResult = await this.gateway.session.get()
    if (!sessionResult.ok) {
      runInAction(() => {
        this.session = null
        this.books = []
        this.currentBookId = ''
        this.entitlements = null
        this.capabilities = null
        this.error = sessionResult.code === 'unauthorized' ? '' : sessionResult.message
        this.requiresLogin = sessionResult.code === 'unauthorized'
        this.requiresPrivacyConsent = false
        this.requiresOnboarding = false
        this.ready = true
      })
      return
    }
    if (sessionResult.data.privacyConsentRequired || sessionResult.data.status === 'onboarding') {
      runInAction(() => {
        this.session = sessionResult.data
        this.books = []
        this.currentBookId = ''
        this.entitlements = null
        this.capabilities = null
        this.requiresLogin = false
        this.requiresPrivacyConsent = sessionResult.data.privacyConsentRequired
        this.requiresOnboarding = !sessionResult.data.privacyConsentRequired && sessionResult.data.status === 'onboarding'
        this.error = ''
        this.ready = true
      })
      return
    }
    const [booksResult, entitlementResult, capabilitiesResult] = await Promise.all([this.gateway.books.list(), this.gateway.entitlements.get(), this.gateway.capabilities.get()])
    runInAction(() => {
      this.session = sessionResult.data
      this.requiresLogin = false
      this.requiresPrivacyConsent = false
      this.requiresOnboarding = false
      this.capabilities = capabilitiesResult.ok ? capabilitiesResult.data : null
      if (!booksResult.ok) {
        this.books = []
        this.currentBookId = ''
        this.entitlements = null
        this.error = booksResult.message
        this.ready = true
        return
      }
      this.books = booksResult.data
      this.currentBookId = booksResult.data[0]?.id ?? ''
      this.entitlements = entitlementResult.ok ? entitlementResult.data : { plan: 'free', recognitionUsed: 0, recognitionLimit: 0, importUsed: 0, importLimit: 0 }
      this.error = ''
      this.ready = true
    })
  }

  async switchBook(bookId: string): Promise<void> {
    const result = await this.gateway.books.switchBook(bookId)
    runInAction(() => { if (result.ok) this.currentBookId = result.data.id; else this.error = result.message })
  }
}
