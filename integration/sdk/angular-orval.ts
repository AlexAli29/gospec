import '@angular/compiler'
import { Component, inject, provideZonelessChangeDetection, signal } from '@angular/core'
import { HttpErrorResponse, provideHttpClient } from '@angular/common/http'
import { bootstrapApplication } from '@angular/platform-browser'
import { firstValueFrom } from 'rxjs'
import { ApiService } from './client.js'
import { check } from './wire-check.js'

@Component({
  selector: 'items-app',
  standalone: true,
  template: `<p>Page {{ page() }}</p>
    <form (submit)="submit($event, name.value)">
      <input #name /><button>Create</button><output>{{ result() }}</output>
    </form>`,
})
class ItemsApp {
  readonly api = inject(ApiService)
  readonly page = signal('')
  readonly result = signal('')
  async ngOnInit() {
    const item = await firstValueFrom(this.api.getApiV1ItemsId('42', { observe: 'response' }))
    check(item.status === 200 && item.body?.name === 'alpha')
    const update = await firstValueFrom(
      this.api.patchApiV1ItemsId('42', { name: 'new' }, { observe: 'response' }),
    )
    check(update.body?.name === 'new')
    const removed = await firstValueFrom(this.api.deleteApiV1ItemsId('42', { observe: 'response' }))
    check(removed.status === 204)
    try {
      await firstValueFrom(this.api.postApiV1Items({ name: '' }))
      throw Error('missing failure')
    } catch (e) {
      check(
        e instanceof HttpErrorResponse && e.status === 400 && e.error.message === 'name required',
      )
    }
    try {
      await firstValueFrom(this.api.getApiV1ItemsId('no'))
      throw Error('missing failure')
    } catch (e) {
      check(e instanceof HttpErrorResponse && e.status === 404 && e.error.message === 'missing')
    }
    const list = await firstValueFrom(
      this.api.getApiV1Items({ page: '3' }, { observe: 'response' }),
    )
    check(
      list.body?.items?.[0]?.id === '42' &&
        list.headers.get('X-Route') === 'GET /api/v1/items?page=3',
    )
    this.page.set(list.body.page)
  }
  async submit(event: Event, name: string) {
    event.preventDefault()
    try {
      const created = await firstValueFrom(
        this.api.postApiV1Items({ name }, { observe: 'response' }),
      )
      check(created.status === 201 && created.body?.id === '42')
      this.result.set(created.body.name)
    } catch (e) {
      check(e instanceof HttpErrorResponse && e.status === 400)
      this.result.set(e.error.message)
    }
  }
}
bootstrapApplication(ItemsApp, {
  providers: [provideZonelessChangeDetection(), provideHttpClient(), ApiService],
}).catch((e) => {
  throw e
})
