// /radio?u=<F1 team radio url> fetches one team radio file for the F1 Live Tracker, so it can be written out.
// F1 does not let a web page read these files (no CORS). Only F1's own radio files pass, only for the dashboard.
const PATH = /^\/static\/\d{4}\/[A-Za-z0-9_\-]+\/[A-Za-z0-9_\-]+\/TeamRadio\/[A-Za-z0-9_\-]+\.mp3$/
const allowed = o => o === 'https://unlucky89lj.github.io' || /^http:\/\/(localhost|127\.0\.0\.1)(:\d+)?$/.test(o || '')

export default async (req) => {
  const origin = req.headers.get('origin')
  if (!allowed(origin)) return new Response('alleen voor de F1 Live Tracker', { status: 403 })
  const cors = { 'Access-Control-Allow-Origin': origin, Vary: 'Origin' }
  if (req.method === 'OPTIONS') return new Response(null, { status: 204, headers: { ...cors, 'Access-Control-Allow-Methods': 'GET' } })
  let u
  try { u = new URL(new URL(req.url).searchParams.get('u') || '') } catch { u = null }
  if (!u || u.protocol !== 'https:' || u.host !== 'livetiming.formula1.com' || u.search || u.hash || u.username || !PATH.test(u.pathname))
    return new Response('alleen boardradio van F1', { status: 400, headers: cors })
  let r
  try { r = await fetch('https://livetiming.formula1.com' + u.pathname, { redirect: 'manual', signal: AbortSignal.timeout(15000) }) }
  catch { return new Response('F1 niet bereikbaar', { status: 502, headers: cors }) }
  if (r.status !== 200) return new Response('F1 gaf ' + r.status, { status: 502, headers: cors })
  const len = +r.headers.get('content-length') || 0
  if (len > 4 << 20) return new Response('bestand te groot', { status: 502, headers: cors })
  const body = await r.arrayBuffer()
  if (body.byteLength > 4 << 20) return new Response('bestand te groot', { status: 502, headers: cors })
  // radio files never change: let the browser and Netlify's CDN keep them
  return new Response(body, { headers: { ...cors, 'Content-Type': 'audio/mpeg', 'Cache-Control': 'public, max-age=86400', 'Netlify-CDN-Cache-Control': 'public, max-age=31536000, immutable', 'Netlify-Vary': 'query=u,header=Origin' } })
}

export const config = { path: '/radio', method: ['GET', 'OPTIONS'] }
