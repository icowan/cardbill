import { action, computed, makeObservable, observable, runInAction } from 'mobx-miniprogram'
import type { FinanceGateway } from '../core/gateway'
import type { Book, Capabilities, Entitlements, Session } from '../core/types'

export class AppStore {
  session: Session | null = null
  books: Book[] = []
  currentBookId = ''
  amountsHidden = false
  private revision = 0
  entitlements: Entitlements | null = null
  capabilities: Capabilities | null = null
  ready = false
  requiresLogin = false
  requiresPrivacyConsent = false
  requiresOnboarding = false
  error = ''

  constructor(private readonly gateway: FinanceGateway) {
    // Pages pass whole API snapshots to setData. Keep nested values serializable, free of MobX internals.
    makeObservable(this, { amountsHidden: observable, toggleAmounts: action, session: observable.ref, books: observable.ref, currentBookId: observable, entitlements: observable.ref, capabilities: observable.ref, ready: observable, requiresLogin: observable, requiresPrivacyConsent: observable, requiresOnboarding: observable, error: observable, currentBook: computed, bootstrap: action, switchBook: action })
  }

  get currentBook(): Book | null { return this.books.find(book => book.id === this.currentBookId) ?? this.books[0] ?? null }

  toggleAmounts() { this.amountsHidden = !this.amountsHidden }

  async bootstrap(): Promise<void> {
    const revision = ++this.revision
    const sessionResult = await this.gateway.session.get()
    if (revision !== this.revision) return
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
    if (revision !== this.revision) return
    const books = booksResult.ok ? booksResult.data : []
    const target = books.find(item => item.id === this.currentBookId && this.session?.accountId === sessionResult.data.accountId) || books[0]
    const selected = target && this.currentBookId !== target.id ? await this.gateway.books.switchBook(target.id) : null
    if (revision !== this.revision) return
    runInAction(() => {
      this.session = sessionResult.data
      this.requiresLogin = false
      this.requiresPrivacyConsent = false
      this.requiresOnboarding = false
      this.capabilities = capabilitiesResult.ok ? capabilitiesResult.data : null
      if (!booksResult.ok || (selected && !selected.ok)) {
        this.books = []
        this.currentBookId = ''
        this.entitlements = null
        this.error = !booksResult.ok ? booksResult.message : selected && !selected.ok ? selected.message : '账本读取失败'
        this.ready = true
        return
      }
      this.books = booksResult.data
      this.currentBookId = target?.id ?? ''
      this.entitlements = entitlementResult.ok ? entitlementResult.data : { plan: 'free', recognitionUsed: 0, recognitionLimit: 0, importUsed: 0, importLimit: 0 }
      this.error = ''
      this.ready = true
    })
  }

  async switchBook(bookId: string): Promise<void> {
    const revision = ++this.revision
    const result = await this.gateway.books.switchBook(bookId)
    if (revision !== this.revision) return
    runInAction(() => {
      if (result.ok) {
        this.currentBookId = result.data.id
        this.books = [result.data, ...this.books.filter(book => book.id !== result.data.id)]
        this.error = ''
      } else this.error = result.message
    })
  }
}
