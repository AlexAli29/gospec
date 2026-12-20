// Render only local, inert document data. Descriptions are always plain text.
const find = (id) => document.getElementById(id)
const nav = document.querySelector('nav')
const main = find('operation')
const filter = find('filter')
const toggle = find('toggle')
const entries = new Map()
const make = (tag, text, cls) => {
  const node = document.createElement(tag)
  if (text !== undefined) node.textContent = String(text)
  if (cls) node.className = cls
  return node
}
const chip = (method) => make('span', method, 'verb ' + method.toLowerCase())
const anchor = (label, id) => {
  const a = make('a', label)
  a.href = '#' + encodeURIComponent(id)
  return a
}
function type(schema = {}) {
  if (schema.$ref) {
    const name = schema.$ref.split('/').at(-1).replaceAll('~1', '/').replaceAll('~0', '~')
    return entries.has('schema/' + name) ? anchor(name, 'schema/' + name) : make('span', name)
  }
  const label = make('span', undefined, 'meta')
  const variants = schema.oneOf || schema.anyOf || schema.allOf
  if (variants) {
    variants.forEach((item, i) => {
      if (i) label.append(schema.allOf ? ' & ' : ' | ')
      label.append(type(item))
    })
  } else if (schema.type === 'array') label.append(type(schema.items), '[]')
  else
    label.append(Array.isArray(schema.type) ? schema.type.join(' | ') : schema.type || 'unspecified')
  if (schema.nullable) label.append(' | null')
  if (schema.format) label.append(' · ' + schema.format)
  if (schema.enum) label.append(' · ' + schema.enum.map(String).join(', '))
  return label
}
function field(name, schema, required, location, description) {
  const row = make('div', undefined, 'field')
  const title = make('div', undefined, 'label')
  title.append(make('code', name))
  if (location) title.append(make('span', location, 'meta'))
  title.append(type(schema))
  if (required) title.append(make('span', 'Required', 'required'))
  row.append(title)
  if (description) row.append(make('p', description))
  return row
}
function section(container, title, rows) {
  if (!rows.length) return
  const box = make('section')
  box.append(make('h2', title), ...rows)
  container.append(box)
}
function content(block) {
  return Object.entries(block?.content || {}).map(([mime, entry]) => {
    const row = make('div', undefined, 'media')
    row.append(mime, ' · ', type(entry.schema))
    return row
  })
}
function details(container, model) {
  const props = Object.entries(model.properties || {})
  section(
    container,
    'Properties',
    props.map(([key, s]) => field(key, s, model.required?.includes(key), '', s.description)),
  )
  if (!props.length) section(container, 'Type', [type(model)])
}
function operation(container, op) {
  section(
    container,
    'Parameters',
    (op.parameters || []).map((p) => field(p.name, p.schema || p, p.required, p.in, p.description)),
  )
  if (op.requestBody) {
    const rows = content(op.requestBody)
    if (op.requestBody.required) rows.unshift(make('p', 'Required', 'required'))
    section(container, 'Request body', rows)
  }
  if (op.security?.length) {
    section(
      container,
      'Security',
      op.security.map((group) =>
        make(
          'p',
          Object.entries(group)
            .map(([k, scopes]) => [k, ...scopes].join(' · '))
            .join(' + ') || 'Anonymous',
        ),
      ),
    )
  }
  section(
    container,
    'Responses',
    Object.entries(op.responses || {}).map(([code, res]) => {
      const row = make('div', undefined, 'response')
      const title = make('div', undefined, 'responseTitle')
      const desc = res.description === 'HTTP ' + code ? '' : res.description
      title.append(
        make('span', code, Number(code) >= 400 ? 'status error' : 'status'),
        desc || res.$ref || '',
      )
      row.append(title, ...content(res))
      if (res.schema) row.append(type(res.schema))
      for (const [name, h] of Object.entries(res.headers || {})) {
        const line = make('div', 'Header · ' + name + ' · ', 'media')
        line.append(type(h.schema || h))
        row.append(line)
      }
      return row
    }),
  )
}
function source(model) {
  const text = JSON.stringify(model, null, 2)
  const panel = make('div', undefined, 'raw')
  const title = make('div', undefined, 'rawHeading')
  const copy = make('button', 'Copy')
  copy.setAttribute('aria-live', 'polite')
  const code = make('pre')
  code.tabIndex = 0
  code.setAttribute('aria-label', 'JSON source')
  const parts = text.split(/("(?:[^"\\]|\\.)*")/g)
  parts.forEach((part, i) => {
    if (i % 2 === 0) code.append(part)
    else code.append(make('span', part, parts[i + 1]?.startsWith(':') ? 'key' : 'str'))
  })
  copy.onclick = async () => {
    try {
      await navigator.clipboard.writeText(text)
      copy.textContent = 'Copied'
    } catch {
      const range = document.createRange()
      range.selectNodeContents(code)
      const selection = getSelection()
      selection.removeAllRanges()
      selection.addRange(range)
      copy.textContent = 'Selected'
    }
    setTimeout(() => (copy.textContent = 'Copy'), 1800)
  }
  title.append(make('h2', 'JSON source'), copy)
  panel.append(title, code)
  return panel
}
function select(focus) {
  if (!entries.size) return
  let id
  try {
    id = decodeURIComponent(location.hash.slice(1))
  } catch {
    id = ''
  }
  const entry = entries.get(id) || entries.values().next().value
  for (const { link } of entries.values()) link.removeAttribute('aria-current')
  entry.link.setAttribute('aria-current', 'location')
  const { model, method, name } = entry
  const label = method ? 'Operation' : 'Schema'
  const heading = method ? model.summary || model.operationId || method + ' ' + name : name
  const contentBox = make('div', undefined, 'content')
  const left = make('div')
  main.replaceChildren(make('p', label, 'eyebrow'), make('h1', heading))
  if (method) {
    const request = make('div', undefined, 'request')
    request.append(chip(method), make('code', name))
    main.append(request)
    if (model.summary && model.operationId) main.append(make('p', model.operationId, 'muted'))
    operation(left, model)
  } else details(left, model)
  if (model.description) main.append(make('p', model.description, 'description'))
  contentBox.append(left, source(model))
  main.append(contentBox)
  if (focus) {
    toggle.setAttribute('aria-expanded', 'false')
    main.focus({ preventScroll: true })
    window.scrollTo(0, 0)
  }
}
function register(id, name, method, model) {
  const link = anchor('', id)
  link.className = 'item'
  if (method) link.append(chip(method))
  link.append(make('span', name))
  link.onclick = () => {
    if (location.hash === link.hash) select(true)
  }
  const searchable = [name, method, model.summary, model.operationId].join(' ').toLowerCase()
  entries.set(id, { name, method, model, link, searchable })
}
function search() {
  nav.replaceChildren()
  const term = filter.value.trim().toLowerCase()
  const matches = Array.from(entries.values()).filter((item) => item.searchable.includes(term))
  for (const [label, methods] of [
    ['Operations', true],
    ['Schemas', false],
  ]) {
    const found = matches.filter((item) => Boolean(item.method) === methods)
    if (!found.length) continue
    const heading = make('h2', label)
    heading.append(make('span', found.length))
    nav.append(heading, ...found.map((item) => item.link))
  }
  find('empty').hidden = matches.length !== 0
}
function initialize(doc) {
  document.title = doc.info.title + ' · GoSpec'
  find('title').textContent = doc.info.title
  find('version').textContent =
    doc.info.version + ' / ' + (doc.openapi ? 'OpenAPI ' + doc.openapi : 'Swagger ' + doc.swagger)
  for (const [path, ops] of Object.entries(doc.paths)) {
    for (const method of ['get', 'post', 'put', 'patch', 'delete', 'head', 'options', 'trace']) {
      if (ops[method]) register(method + '/' + path, path, method.toUpperCase(), ops[method])
    }
  }
  for (const [key, schema] of Object.entries(doc.components?.schemas || doc.definitions || {}))
    register('schema/' + key, key, '', schema)
  if (!entries.size) find('state').textContent = 'This specification has no operations or schemas.'
  search()
  select(false)
  filter.oninput = search
  filter.onkeydown = (e) => {
    if (e.key === 'Enter') nav.querySelector('a')?.click()
  }
  toggle.onclick = () =>
    toggle.setAttribute('aria-expanded', String(toggle.getAttribute('aria-expanded') !== 'true'))
  window.onhashchange = () => select(true)
  document.addEventListener('keydown', (event) => {
    if (
      event.key === '/' &&
      event.target !== filter &&
      !event.ctrlKey &&
      !event.metaKey &&
      !event.altKey
    ) {
      event.preventDefault()
      toggle.setAttribute('aria-expanded', 'true')
      filter.focus()
    }
  })
}
async function load() {
  const response = await fetch('/contract.json')
  if (!response.ok) throw Error('HTTP ' + response.status)
  return response.json()
}
load()
  .then(initialize)
  .catch(() => {
    find('state').textContent =
      'Could not read the local specification. Reload the page to try again.'
  })
