// These imports bind the same checked consumer to each generated transport.
export function consumer(profile) {
  let body
  const header = "import {exercise} from './checks.js'\nimport {baseUrl} from './config.js'\n"
  const isZod = profile.endsWith('-zod')
  const schemas = isZod ? ', {event,page}' : ''
  const checked = (events, values) =>
    'await exercise(async kind=>' + events + ', async value=>' + values + schemas + ')'
  const pair = (mod, extra = '') =>
    "import { getEvents,getValues } from './" +
    mod +
    ".js'\n" +
    extra +
    '\n' +
    checked('(await getEvents({kind})).data', '(await getValues({value})).data')
  if (profile === 'F02-axios')
    body =
      "import { getApi } from './client.js'\nconst {getEvents,getValues}=getApi()\n" +
      checked('(await getEvents({kind})).data', '(await getValues({value})).data')
  else if (/^F0[123]-/.test(profile)) {
    body = pair(
      profile === 'F01-tags' ? 'default' : 'client',
      isZod
        ? "import {GetEventsResponse as event,GetValuesResponse as page} from './schemas.js'"
        : '',
    )
  } else if (profile === 'F04-openapi-fetch' || profile === 'F05-zod') {
    body =
      (isZod
        ? "import { zGetEventsResponse as event,zGetValuesResponse as page } from './generated/zod.gen.js'\n"
        : '') +
      "import createClient from 'openapi-fetch'\nimport type {paths} from './client.js'\nconst api=createClient<paths>({baseUrl})\n" +
      checked(
        "{const r=await api.GET('/events',{params:{query:{kind}}});if(!r.data)throw Error('no event');return r.data}",
        "{const r=await api.GET('/values',{params:{query:{value}}});if(!r.data)throw Error('no value');return r.data}",
      )
  } else if (profile.startsWith('F05-')) {
    body =
      "import {getEvents,getValues} from './generated/sdk.gen.js'\nimport {client} from './generated/client.gen.js'\nclient.setConfig({baseUrl})\n" +
      checked(
        '(await getEvents({query:{kind},throwOnError:true})).data',
        '(await getValues({query:{value},throwOnError:true})).data',
      )
  } else if (profile === 'F06-react-query') {
    body =
      "import {getEvents,getValues} from './generated/clients/index.js'\n" +
      checked('getEvents({kind},{baseURL:baseUrl})', 'getValues({value},{baseURL:baseUrl})')
  } else if (profile.startsWith('F06-')) {
    body = pair(
      'generated/clients/index',
      isZod
        ? "import {getEventsQueryResponseSchema as event} from './generated/zod/getEventsSchema.js'\nimport {getValuesQueryResponseSchema as page} from './generated/zod/getValuesSchema.js'"
        : '',
    )
  } else if (profile === 'F07-fetch' || profile === 'F08-axios') {
    body =
      "import {Configuration,DefaultApi} from './generated/index.js'\nconst api=new DefaultApi(new Configuration({basePath:baseUrl}))\n" +
      (profile === 'F07-fetch'
        ? checked('api.getEvents({kind})', 'api.getValues({value})')
        : checked('(await api.getEvents(kind)).data', '(await api.getValues(value)).data'))
  } else if (profile === 'F09-angular') {
    body = `import '@angular/compiler'
import {provideZonelessChangeDetection} from '@angular/core'
import {provideHttpClient} from '@angular/common/http'
import {createApplication} from '@angular/platform-browser'
import {firstValueFrom} from 'rxjs'
import {DefaultService,BASE_PATH} from './generated/index.js'
const app=await createApplication({providers:[provideHttpClient(),provideZonelessChangeDetection(),{provide:BASE_PATH,useValue:location.origin}]})
const api=app.injector.get(DefaultService)
await exercise(kind=>firstValueFrom(api.getEvents(kind)),value=>firstValueFrom(api.getValues(value)))
app.destroy()
document.body.textContent='Advanced HTTP passed'`
  } else if (profile === 'F10-rtk') {
    body = `import {configureStore} from '@reduxjs/toolkit'
import {api} from './generated/client.js'
const store=configureStore({reducer:{[api.reducerPath]:api.reducer},middleware:get=>get().concat(api.middleware)})
try {
await exercise(kind=>store.dispatch(api.endpoints.getEvents.initiate({kind})).unwrap(),value=>store.dispatch(api.endpoints.getValues.initiate({value})).unwrap())
}finally{store.dispatch(api.util.resetApiState())}`
  } else if (profile.startsWith('F11-')) {
    const options = profile.endsWith('-fetch') ? '{baseUrl}' : '{baseURL:baseUrl}'
    body =
      (profile.includes('modular')
        ? "import {Events} from './generated/Events.js'\nimport {Values} from './generated/Values.js'\nconst events=new Events(" +
          options +
          '),values=new Values(' +
          options +
          ')\n'
        : "import {Api} from './generated/Api.js'\nconst {events,values}=new Api(" +
          options +
          ')\n') +
      checked('(await events.getEvents({kind})).data', '(await values.getValues({value})).data')
  } else if (profile === 'F12-fetch') {
    body =
      "import {Client} from './generated/client.js'\nconst client=new Client(baseUrl)\n" +
      checked('(await client.getEvents(kind)).result', '(await client.getValues(value)).result')
  } else throw Error('Unrecognized transport')
  return header + body + '\n'
}
