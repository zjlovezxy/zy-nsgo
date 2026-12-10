declare const host: {
  config(): { baseUrl: string; proxyUrl: string; direct: boolean };
  hmacSHA256Hex(secret: string, message: string): string;
  sha256Hex(message: string): string;
  md5Hex(message: string): string;
  randomHex(numBytes: number): string;
  nowMillis(): number;
  kvGet(key: string): string | undefined;
  kvSet(key: string, value: string | null | undefined): void;
  getCookieHeader(rawUrl: string): string;
  importCookie(rawCookie: string, targetUrl?: string): void;
  clearCookies(): void;
};

export interface CatalogCard {
  id: string;
  work_id?: string;
  title: string;
  content_kind?: string;
  year?: number;
  area?: string;
  language?: string;
  genres?: string[];
  actors?: string[];
  directors?: string[];
  poster_url?: string;
  backdrop_url?: string;
  remarks?: string;
  description?: string;
  heat_value?: number;
  score?: string;
  playable?: boolean;
}

export interface FeedSection {
  id: string;
  type?: string;
  title: string;
  subtitle?: string;
  cards: CatalogCard[];
}

export interface HomeFeed {
  sections: FeedSection[];
  next_cursor?: string;
  has_more?: boolean;
}

export interface BrowseQuery {
  query?: string;
  kind?: string;
  genre?: string;
  area?: string;
  year?: string;
  sort?: string;
  page?: number;
  limit?: number;
  filters?: Record<string, string>;
}

export interface BrowsePage {
  cards: CatalogCard[];
  page: number;
  has_more: boolean;
}

export interface Suggestion {
  label: string;
  subtitle?: string;
  variant_id?: string;
  playable?: boolean;
}

export interface WorkDetail {
  card: CatalogCard;
  description?: string;
  current_episode_count?: number;
  total_episode_count?: number;
  episode_progress_text?: string;
}

export interface EpisodeItem {
  id: string;
  number: number;
  track?: string;
  key?: string;
  title: string;
  token: string;
  playback_count?: number;
}

export interface EpisodePage {
  episodes: EpisodeItem[];
  offset: number;
  limit: number;
  total_count: number;
  has_more: boolean;
}

export interface LineOption {
  id: string;
  provider_id: string;
  label: string;
  url: string;
  url_kind: string;
  resolve_required?: boolean;
  preference_weight?: number;
  quality?: string;
}

export interface EpisodeResolve {
  episode_id: string;
  episode_token: string;
  display_name?: string;
  episode_number?: number;
  prev_episode_token?: string;
  next_episode_token?: string;
  lines: LineOption[];
}

export interface ResolvedStream {
  stream_url: string;
  url_kind: string;
  provider_id?: string;
  label?: string;
  headers?: Record<string, string>;
  sniff_container_magic?: boolean;
  episode_id?: string;
  episode_token?: string;
  display_name?: string;
  next_episode_token?: string;
  lines?: LineOption[];
}

interface CmsSite {
  key: string;
  name: string;
  api: string;
}

interface CmsEpisode {
  name: string;
  url: string;
}

interface CmsPlaySource {
  name: string;
  episodes: CmsEpisode[];
}

interface CmsVod {
  id: string;
  title: string;
  typeName: string;
  pic: string;
  year: number;
  area: string;
  lang: string;
  remarks: string;
  actors: string[];
  directors: string[];
  content: string;
  playFrom: string;
  playUrl: string;
}

interface CmsPage {
  page: number;
  pageCount: number;
  total: number;
  classes: { id: string; name: string }[];
  list: CmsVod[];
}

const KV_SITES_KEY = "cms_sites_v1";
const KV_ACTIVE_SITE_KEY = "cms_active_site_v1";

function getActiveSiteKey(): string {
  return trimStr(host.kvGet(KV_ACTIVE_SITE_KEY));
}

function setActiveSiteKey(key: string): void {
  host.kvSet(KV_ACTIVE_SITE_KEY, trimStr(key));
}

function resolveActiveSite(sites: CmsSite[]): CmsSite {
  const activeKey = getActiveSiteKey();
  if (activeKey) {
    const found = sites.find((s) => s.key === activeKey);
    if (found) return found;
  }
  return sites[0];
}

function trimStr(v: unknown): string {
  return typeof v === "string" ? v.trim() : v == null ? "" : String(v).trim();
}

function splitCsv(raw: unknown): string[] {
  const s = trimStr(raw);
  if (!s) return [];
  return s
    .split(/[,，/]/g)
    .map((x) => x.trim())
    .filter((x) => x.length > 0);
}

function stripHtml(raw: unknown): string {
  return trimStr(raw)
    .replace(/<[^>]+>/g, " ")
    .replace(/\s+/g, " ")
    .trim();
}

function loadSites(): CmsSite[] {
  const sites: CmsSite[] = [];
  const raw = trimStr(host.kvGet(KV_SITES_KEY));
  if (raw) {
    try {
      const parsed = JSON.parse(raw);
      if (Array.isArray(parsed)) {
        for (const item of parsed) {
          const api = trimStr(item?.api);
          if (!api) continue;
          sites.push({
            key: trimStr(item?.key) || host.md5Hex(api).slice(0, 8),
            name: trimStr(item?.name) || safeHost(api),
            api,
          });
        }
      }
    } catch {
      // ignore corrupted kv
    }
  }
  const cfgBase = trimStr(host.config()?.baseUrl);
  if (cfgBase && !sites.some((s) => s.api === cfgBase)) {
    sites.unshift({
      key: host.md5Hex(cfgBase).slice(0, 8),
      name: safeHost(cfgBase),
      api: cfgBase,
    });
  }
  return sites;
}

function saveSites(sites: CmsSite[]): void {
  host.kvSet(KV_SITES_KEY, JSON.stringify(sites));
}

function safeHost(rawUrl: string): string {
  const m = rawUrl.match(/^https?:\/\/([^/?#]+)/i);
  return m ? m[1] : rawUrl;
}

function extractSitesFromJson(parsed: any): CmsSite[] {
  const out: CmsSite[] = [];
  const pushItem = (item: any, fallbackKey?: string) => {
    // 兼容 TVBox 格式：若显式指定了 type，仅收录 CMS (type 0 XML / type 1 JSON) 站点，跳过安卓 Jar (type 3)
    if (item && typeof item.type === "number" && item.type !== 0 && item.type !== 1) {
      return;
    }
    const api = trimStr(item?.api || item?.url || item?.apiUrl);
    if (!/^https?:\/\//i.test(api)) return;
    const key = trimStr(item?.key || fallbackKey) || host.md5Hex(api).slice(0, 8);
    const name = trimStr(item?.name || item?.title) || safeHost(api);
    out.push({ key, name, api });
  };

  if (Array.isArray(parsed)) {
    for (const item of parsed) pushItem(item);
    return out;
  }
  if (parsed && typeof parsed === "object") {
    if (Array.isArray(parsed.sites)) {
      for (const item of parsed.sites) pushItem(item);
      return out;
    }
    if (parsed.api_site && typeof parsed.api_site === "object") {
      for (const [k, v] of Object.entries(parsed.api_site)) {
        pushItem(v, k);
      }
      return out;
    }
    if (parsed.api || parsed.url || parsed.apiUrl) {
      pushItem(parsed);
      return out;
    }
  }
  return out;
}

function mergeSites(incoming: CmsSite[]): CmsSite[] {
  const existing = loadSites();
  const byApi = new Map<string, CmsSite>();
  for (const s of existing) byApi.set(s.api, s);
  for (const s of incoming) {
    byApi.set(s.api, s);
  }
  const merged = Array.from(byApi.values());
  saveSites(merged);
  return merged;
}

function addOrSelectSite(rawInput: string): CmsSite {
  let api = trimStr(rawInput);
  if (api.toLowerCase().startsWith("addsite:")) {
    api = api.slice("addsite:".length).trim();
  }
  if (!/^https?:\/\//i.test(api)) {
    throw new Error("zycms: invalid site url, must start with http:// or https://");
  }
  const key = host.md5Hex(api).slice(0, 8);
  const sites = loadSites().filter((s) => s.api !== api);
  const site: CmsSite = { key, name: safeHost(api), api };
  sites.unshift(site);
  saveSites(sites);
  return site;
}

async function batchImportSites(rawInput: string): Promise<{ added: CmsSite[]; total: number }> {
  const s = trimStr(rawInput);
  if (!s) {
    throw new Error("zycms: empty import input");
  }

  // 1. 远程订阅 JSON: sub:https://... 或以 .json 结尾的 URL（优先 okhttp/3.15 协商，失败回退默认 UA）
  if (s.toLowerCase().startsWith("sub:") || /^https?:\/\/\S+\.json(\?\S*)?$/i.test(s)) {
    const subUrl = s.toLowerCase().startsWith("sub:") ? s.slice(4).trim() : s;
    let res = await fetch(subUrl, {
      headers: {
        "User-Agent": "okhttp/3.15",
        Accept: "application/json, text/plain, */*",
      },
    });
    if (!res.ok) {
      res = await fetch(subUrl, { headers: { Accept: "application/json, text/plain, */*" } });
    }
    if (!res.ok) {
      throw new Error(`zycms: subscription HTTP ${res.status}`);
    }
    const text = await res.text();
    const parsed = JSON.parse(text.replace(/^\uFEFF/, "").trim());
    const extracted = extractSitesFromJson(parsed);
    if (extracted.length === 0) {
      throw new Error("zycms: no valid CMS sites found in subscription JSON");
    }
    const total = mergeSites(extracted);
    return { added: extracted, total: total.length };
  }

  // 2. 直接粘贴 JSON（数组 / {sites:[...]} / {api_site:{...}}）
  if (s.startsWith("[") || s.startsWith("{")) {
    const parsed = JSON.parse(s);
    const extracted = extractSitesFromJson(parsed);
    if (extracted.length === 0) {
      throw new Error("zycms: no valid CMS sites found in JSON");
    }
    const total = mergeSites(extracted);
    return { added: extracted, total: total.length };
  }

  // 3. 多行 / 逗号 / 空格分隔的多个 URL
  const urls = s
    .split(/[\s,，;；]+/)
    .map((u) => u.trim())
    .filter((u) => /^https?:\/\//i.test(u));
  if (urls.length > 0) {
    const extracted: CmsSite[] = urls.map((api) => ({
      key: host.md5Hex(api).slice(0, 8),
      name: safeHost(api),
      api,
    }));
    const total = mergeSites(extracted);
    return { added: extracted, total: total.length };
  }

  throw new Error("zycms: unrecognized batch import format");
}

function encodeVariantId(siteKey: string, vodId: string): string {
  return `zycms::${siteKey}::${vodId}`;
}

function decodeVariantId(variantId: string): { siteKey: string; vodId: string } {
  const s = trimStr(variantId);
  const parts = s.split("::");
  if (parts.length >= 3 && parts[0] === "zycms") {
    return { siteKey: parts[1], vodId: parts.slice(2).join("::") };
  }
  const sites = loadSites();
  return { siteKey: sites[0]?.key || "", vodId: s };
}

function encodeEpisodeToken(siteKey: string, vodId: string, epIndex: number): string {
  return `${siteKey}::${vodId}::${epIndex}`;
}

function decodeEpisodeToken(token: string): { siteKey: string; vodId: string; epIndex: number } {
  const parts = trimStr(token).split("::");
  if (parts.length < 3) {
    throw new Error("zycms: invalid episode token");
  }
  const epIndex = parseInt(parts[parts.length - 1], 10);
  return {
    siteKey: parts[0],
    vodId: parts.slice(1, parts.length - 1).join("::"),
    epIndex: Number.isFinite(epIndex) && epIndex >= 0 ? epIndex : 0,
  };
}

function selectSiteByQuery(raw: string): CmsSite {
  const q = trimStr(raw).toLowerCase();
  const sites = loadSites();
  if (sites.length === 0) {
    throw new Error("zycms: 尚未导入任何资源站");
  }
  const idx = parseInt(q, 10);
  if (Number.isFinite(idx) && idx >= 1 && idx <= sites.length) {
    const target = sites[idx - 1];
    setActiveSiteKey(target.key);
    return target;
  }
  const matched = sites.find(
    (s) => s.key.toLowerCase() === q || s.name.toLowerCase().includes(q) || s.api.toLowerCase().includes(q),
  );
  if (!matched) {
    throw new Error(`zycms: 未找到匹配 "${raw}" 的资源站`);
  }
  setActiveSiteKey(matched.key);
  return matched;
}

function findSite(siteKey: string): CmsSite {
  const sites = loadSites();
  if (sites.length === 0) {
    throw new Error(
      "zycms: 未配置片源。请在搜索框输入 addsite:https://你的采集站/api.php/provide/vod 添加片源",
    );
  }
  if (!siteKey) return resolveActiveSite(sites);
  return sites.find((s) => s.key === siteKey) || resolveActiveSite(sites);
}

function buildApiUrl(base: string, params: Record<string, string>): string {
  const sep = base.includes("?") ? "&" : "?";
  const qs = Object.entries(params)
    .filter(([, v]) => v !== "")
    .map(([k, v]) => `${encodeURIComponent(k)}=${encodeURIComponent(v)}`)
    .join("&");
  return qs ? `${base}${sep}${qs}` : base;
}

function parsePlaySources(playFrom: string, playUrl: string): CmsPlaySource[] {
  const rawUrl = trimStr(playUrl);
  if (!rawUrl) return [];
  const fromParts = trimStr(playFrom).split("$$$");
  const urlParts = rawUrl.split("$$$");
  const out: CmsPlaySource[] = [];
  for (let i = 0; i < urlParts.length; i++) {
    const group = urlParts[i].trim();
    if (!group) continue;
    const lineName = trimStr(fromParts[i]) || `线路 ${i + 1}`;
    const rawEps = group.split("#");
    const episodes: CmsEpisode[] = [];
    for (let j = 0; j < rawEps.length; j++) {
      const ep = rawEps[j].trim();
      if (!ep) continue;
      let epName = `第${j + 1}集`;
      let epUrl = ep;
      const idx = ep.indexOf("$");
      if (idx >= 0) {
        const left = ep.slice(0, idx).trim();
        if (left) epName = left;
        epUrl = ep.slice(idx + 1).trim();
      }
      if (!epUrl) continue;
      episodes.push({ name: epName, url: epUrl });
    }
    if (episodes.length > 0) {
      out.push({ name: lineName, episodes });
    }
  }
  return out;
}

function parseXmlTag(block: string, tag: string): string {
  const re = new RegExp(`<${tag}[^>]*>([\\s\\S]*?)<\\/${tag}>`, "i");
  const m = block.match(re);
  if (!m) return "";
  return m[1].replace(/<!\[CDATA\[([\s\S]*?)\]\]>/g, "$1").trim();
}

function parseCmsText(text: string): CmsPage {
  const trimmed = text.replace(/^\uFEFF/, "").trim();
  if (!trimmed) {
    throw new Error("zycms: empty CMS response");
  }
  if (trimmed.startsWith("<")) {
    const pageMatch = trimmed.match(/<list[^>]*\bpage="(\d+)"/i);
    const pcMatch = trimmed.match(/<list[^>]*\bpagecount="(\d+)"/i);
    const totalMatch = trimmed.match(/<list[^>]*\brecordcount="(\d+)"/i);
    const classes: { id: string; name: string }[] = [];
    const tyRe = /<ty[^>]*\bid="([^"]+)"[^>]*>([\s\S]*?)<\/ty>/gi;
    let tm: RegExpExecArray | null;
    while ((tm = tyRe.exec(trimmed)) !== null) {
      classes.push({ id: tm[1], name: tm[2].replace(/<!\[CDATA\[([\s\S]*?)\]\]>/g, "$1").trim() });
    }
    const list: CmsVod[] = [];
    const vidRe = /<video>([\s\S]*?)<\/video>/gi;
    let vm: RegExpExecArray | null;
    while ((vm = vidRe.exec(trimmed)) !== null) {
      const b = vm[1];
      const dds: string[] = [];
      const flags: string[] = [];
      const ddRe = /<dd[^>]*\bflag="([^"]*)"[^>]*>([\s\S]*?)<\/dd>/gi;
      let dm: RegExpExecArray | null;
      while ((dm = ddRe.exec(b)) !== null) {
        flags.push(dm[1]);
        dds.push(dm[2].replace(/<!\[CDATA\[([\s\S]*?)\]\]>/g, "$1").trim());
      }
      list.push({
        id: parseXmlTag(b, "id"),
        title: parseXmlTag(b, "name"),
        typeName: parseXmlTag(b, "type"),
        pic: parseXmlTag(b, "pic"),
        year: parseInt(parseXmlTag(b, "year"), 10) || 0,
        area: parseXmlTag(b, "area"),
        lang: "",
        remarks: parseXmlTag(b, "note"),
        actors: splitCsv(parseXmlTag(b, "actor")),
        directors: splitCsv(parseXmlTag(b, "director")),
        content: stripHtml(parseXmlTag(b, "des")),
        playFrom: flags.join("$$$"),
        playUrl: dds.join("$$$"),
      });
    }
    return {
      page: pageMatch ? parseInt(pageMatch[1], 10) || 1 : 1,
      pageCount: pcMatch ? parseInt(pcMatch[1], 10) || 1 : 1,
      total: totalMatch ? parseInt(totalMatch[1], 10) || list.length : list.length,
      classes,
      list,
    };
  }

  const data = JSON.parse(trimmed);
  const classes = Array.isArray(data?.class)
    ? data.class.map((c: any) => ({
        id: trimStr(c?.type_id),
        name: trimStr(c?.type_name),
      }))
    : [];
  const rawList = Array.isArray(data?.list) ? data.list : [];
  const list: CmsVod[] = rawList.map((v: any) => ({
    id: trimStr(v?.vod_id),
    title: trimStr(v?.vod_name),
    typeName: trimStr(v?.type_name),
    pic: trimStr(v?.vod_pic),
    year: parseInt(trimStr(v?.vod_year), 10) || 0,
    area: trimStr(v?.vod_area),
    lang: trimStr(v?.vod_lang),
    remarks: trimStr(v?.vod_remarks),
    actors: splitCsv(v?.vod_actor),
    directors: splitCsv(v?.vod_director),
    content: stripHtml(v?.vod_content || v?.vod_blurb),
    playFrom: trimStr(v?.vod_play_from),
    playUrl: trimStr(v?.vod_play_url),
  }));

  return {
    page: Number(data?.page) || 1,
    pageCount: Number(data?.pagecount) || 1,
    total: Number(data?.total) || list.length,
    classes,
    list,
  };
}

async function fetchCms(site: CmsSite, params: Record<string, string>): Promise<CmsPage> {
  const url = buildApiUrl(site.api, params);
  const res = await fetch(url, {
    headers: { Accept: "application/json, application/xml, text/plain, */*" },
  });
  if (!res.ok) {
    throw new Error(`zycms: HTTP ${res.status} from ${site.name}`);
  }
  const text = await res.text();
  return parseCmsText(text);
}

function inferContentKind(typeName: string): string {
  const t = typeName.toLowerCase();
  if (t.includes("电影") || t.includes("片") || t.includes("movie")) return "movie";
  if (t.includes("动漫") || t.includes("动画") || t.includes("anime")) return "anime";
  if (t.includes("综艺") || t.includes("variety")) return "variety";
  if (t.includes("短剧")) return "short_drama";
  return "series";
}

function toCard(site: CmsSite, vod: CmsVod): CatalogCard {
  const id = encodeVariantId(site.key, vod.id);
  return {
    id,
    work_id: id,
    title: vod.title,
    content_kind: inferContentKind(vod.typeName),
    year: vod.year || undefined,
    area: vod.area || undefined,
    language: vod.lang || undefined,
    genres: vod.typeName ? [vod.typeName] : undefined,
    actors: vod.actors.length > 0 ? vod.actors : undefined,
    directors: vod.directors.length > 0 ? vod.directors : undefined,
    poster_url: vod.pic || undefined,
    remarks: vod.remarks || undefined,
    description: vod.content || undefined,
    playable: true,
  };
}

function inferUrlKind(rawUrl: string): string {
  const lower = rawUrl.toLowerCase();
  if (lower.includes(".m3u8")) return "hls";
  if (lower.includes(".mpd")) return "dash";
  return "mp4";
}

async function loadDetailSources(variantID: string): Promise<{
  site: CmsSite;
  vod: CmsVod;
  sources: CmsPlaySource[];
}> {
  const { siteKey, vodId } = decodeVariantId(variantID);
  const site = findSite(siteKey);
  const page = await fetchCms(site, { ac: "detail", ids: vodId });
  const vod = page.list[0];
  if (!vod) {
    throw new Error(`zycms: vod ${vodId} not found on ${site.name}`);
  }
  const sources = parsePlaySources(vod.playFrom, vod.playUrl);
  return { site, vod, sources };
}

export async function homeFeed(cursor: string): Promise<HomeFeed> {
  const sites = loadSites();
  if (sites.length === 0) {
    return {
      sections: [
        {
          id: "setup",
          type: "shelf",
          title: "未配置 Apple CMS 片源",
          subtitle: "在搜索框输入 addsite:https://你的采集站/api.php/provide/vod 即可添加并浏览",
          cards: [],
        },
      ],
      has_more: false,
    };
  }

  const sections: FeedSection[] = [];
  const active = resolveActiveSite(sites);
  const offset = Math.max(0, parseInt(trimStr(cursor), 10) || 0);
  const batchSize = 4;

  if (offset === 0) {
    sections.push({
      id: "sites_switcher",
      type: "shelf",
      title: `已导入资源站（当前：${active.name}）`,
      subtitle: "点开任意站点卡片即可切换默认片源；下方货架会按当前源的原生分类自动生成",
      cards: sites.map((s, idx) => ({
        id: `zycms::__site__::${s.key}`,
        title: `${s.key === active.key ? "✓ " : ""}${idx + 1}. ${s.name}`,
        remarks: s.key === active.key ? "当前使用中" : "点击切换",
        description: `API: ${s.api}`,
        playable: false,
      })),
    });
  }

  try {
    const listPage = await fetchCms(active, { ac: "list", pg: "1" }).catch(() => null);
    let latestPage: CmsPage | null = null;
    if (offset === 0) {
      latestPage = await fetchCms(active, { ac: "detail", pg: "1" });
      if (latestPage.list.length > 0) {
        sections.push({
          id: `site_${active.key}_latest`,
          type: "shelf",
          title: `${active.name} · 最新更新`,
          cards: latestPage.list.slice(0, 12).map((v) => toCard(active, v)),
        });
      }
    }

    // 按当前源的原生分类分页并发生成货架（每次加载 batchSize 个分类，配合 MyDouyin 加载更多）
    const classes = (listPage?.classes || latestPage?.classes || []).filter((c) => c.id && c.name);
    if (offset < classes.length) {
      const slice = classes.slice(offset, offset + batchSize);
      const classPages = await Promise.all(
        slice.map((cls) =>
          fetchCms(active, { ac: "detail", t: cls.id, pg: "1" })
            .then((p) => ({ cls, page: p }))
            .catch(() => null),
        ),
      );
      for (const item of classPages) {
        if (!item || item.page.list.length === 0) continue;
        sections.push({
          id: `site_${active.key}_cls_${item.cls.id}`,
          type: "shelf",
          title: `${active.name} · ${item.cls.name}`,
          cards: item.page.list.slice(0, 12).map((v) => toCard(active, v)),
        });
      }
      const nextOffset = offset + slice.length;
      const hasMore = nextOffset < classes.length;
      return {
        sections,
        next_cursor: hasMore ? String(nextOffset) : undefined,
        has_more: hasMore,
      };
    }
    return { sections, has_more: false };
  } catch {
    if (offset === 0) {
      for (const site of sites.filter((s) => s.key !== active.key).slice(0, 2)) {
        try {
          const page = await fetchCms(site, { ac: "detail", pg: "1" });
          sections.push({
            id: `site_${site.key}`,
            type: "shelf",
            title: `${site.name} · 最新更新`,
            cards: page.list.slice(0, 12).map((v) => toCard(site, v)),
          });
        } catch {
          // skip
        }
      }
    }
    return { sections, has_more: false };
  }
}

export async function browseCatalog(q: BrowseQuery): Promise<BrowsePage> {
  const rawQuery = trimStr(q?.query);
  const lowerQuery = rawQuery.toLowerCase();

  if (lowerQuery === "clearsites") {
    saveSites([]);
    return { cards: [], page: 1, has_more: false };
  }

  if (lowerQuery.startsWith("usesite:")) {
    const chosen = selectSiteByQuery(rawQuery.slice("usesite:".length));
    const page = await fetchCms(chosen, { ac: "detail", pg: "1" });
    return {
      cards: page.list.map((v) => toCard(chosen, v)),
      page: page.page,
      has_more: page.page < page.pageCount,
    };
  }

  if (lowerQuery === "listsites") {
    const sites = loadSites();
    const active = resolveActiveSite(sites);
    return {
      cards: sites.map((s, idx) => ({
        id: `zycms::__site__::${s.key}`,
        title: `${s.key === active.key ? "✓ " : ""}${idx + 1}. ${s.name}`,
        remarks: s.key === active.key ? "当前使用中" : "点击切换",
        description: `站点 Key: ${s.key} | API: ${s.api}`,
        playable: false,
      })),
      page: 1,
      has_more: false,
    };
  }

  // 一键批量导入：JSON / sub:订阅URL / 多URL
  if (
    lowerQuery.startsWith("sub:") ||
    rawQuery.startsWith("[") ||
    rawQuery.startsWith("{") ||
    /^https?:\/\/\S+\.json(\?\S*)?$/i.test(rawQuery) ||
    (rawQuery.includes("http") && /[\s,，;；]/.test(rawQuery))
  ) {
    const { added } = await batchImportSites(rawQuery);
    const first = added[0];
    const page = await fetchCms(first, { ac: "detail", pg: "1" });
    return {
      cards: page.list.map((v) => toCard(first, v)),
      page: page.page,
      has_more: page.page < page.pageCount,
    };
  }

  if (lowerQuery.startsWith("addsite:") || /^https?:\/\/.+\/provide\/vod/i.test(rawQuery)) {
    const added = addOrSelectSite(rawQuery);
    const page = await fetchCms(added, { ac: "detail", pg: "1" });
    return {
      cards: page.list.map((v) => toCard(added, v)),
      page: page.page,
      has_more: page.page < page.pageCount,
    };
  }

  const sites = loadSites();
  if (sites.length === 0) {
    return { cards: [], page: 1, has_more: false };
  }

  const pg = q?.page && q.page > 0 ? q.page : 1;
  if (rawQuery) {
    // 并发全网搜片（同时查询最多 8 个已导入站点）
    const results = await Promise.all(
      sites.slice(0, 8).map((site) =>
        fetchCms(site, { ac: "detail", wd: rawQuery, pg: String(pg) })
          .then((res) => ({ site, res }))
          .catch(() => null),
      ),
    );
    const cards: CatalogCard[] = [];
    let hasMore = false;
    for (const item of results) {
      if (!item) continue;
      for (const v of item.res.list) {
        const card = toCard(item.site, v);
        card.remarks = [item.site.name, card.remarks].filter(Boolean).join(" · ");
        cards.push(card);
      }
      if (item.res.page < item.res.pageCount) hasMore = true;
    }
    return { cards, page: pg, has_more: hasMore };
  }

  const siteFilter = trimStr(q?.filters?.site);
  const kind = trimStr(q?.kind || q?.filters?.kind);
  const area = trimStr(q?.area || q?.filters?.area);
  const year = trimStr(q?.year || q?.filters?.year);

  const keywordMap: Record<string, string[]> = {
    movie: ["电影", "动作", "喜剧", "科幻", "爱情", "恐怖"],
    series: ["剧", "连续剧", "国产", "美剧", "韩剧", "港剧"],
    cn_drama: ["国产", "内地", "大陆剧"],
    us_drama: ["欧美", "美剧", "英剧"],
    kr_drama: ["韩剧", "日剧", "日韩"],
    anime: ["动漫", "动画", "番剧"],
    variety: ["综艺", "真人秀"],
    short: ["短剧"],
    short_drama: ["短剧"],
    doc: ["纪录", "记录"],
  };

  let targetSites: CmsSite[] = [resolveActiveSite(sites)];
  if (siteFilter === "all") {
    targetSites = sites.slice(0, 5);
  } else if (siteFilter) {
    const idx = parseInt(siteFilter, 10);
    if (Number.isFinite(idx) && idx >= 1 && idx <= sites.length) {
      targetSites = [sites[idx - 1]];
      setActiveSiteKey(sites[idx - 1].key);
    }
  }

  const cards: CatalogCard[] = [];
  let hasMore = false;
  for (const site of targetSites) {
    try {
      const params: Record<string, string> = { ac: "detail", pg: String(pg) };
      if (kind) {
        const listPage = await fetchCms(site, { ac: "list", pg: "1" });
        const keys = keywordMap[kind] || [kind];
        const matched = listPage.classes.find((c) => keys.some((k) => c.name.includes(k)));
        if (matched) {
          params.t = matched.id;
        }
      }
      const page = await fetchCms(site, params);
      for (const v of page.list) {
        if (area && v.area && !v.area.includes(area)) continue;
        if (year && v.year && String(v.year) !== year) continue;
        cards.push(toCard(site, v));
      }
      if (page.page < page.pageCount) hasMore = true;
    } catch {
      // skip failing site when aggregating
    }
  }
  return { cards, page: pg, has_more: hasMore };
}

export async function suggest(prefix: string): Promise<Suggestion[]> {
  const q = trimStr(prefix);
  if (!q) return [];
  const sites = loadSites();
  if (sites.length === 0) return [];
  try {
    const res = await fetchCms(sites[0], { ac: "list", wd: q, pg: "1" });
    return res.list.slice(0, 8).map((v) => ({
      label: v.title,
      subtitle: [v.typeName, v.remarks].filter(Boolean).join(" · "),
      variant_id: encodeVariantId(sites[0].key, v.id),
      playable: true,
    }));
  } catch {
    return [];
  }
}

export async function detail(variantID: string): Promise<WorkDetail> {
  if (variantID.startsWith("zycms::__site__::")) {
    const key = variantID.slice("zycms::__site__::".length);
    const sites = loadSites();
    const target = sites.find((s) => s.key === key) || resolveActiveSite(sites);
    setActiveSiteKey(target.key);
    const page = await fetchCms(target, { ac: "detail", pg: "1" });
    const first = page.list[0];
    return {
      card: {
        id: variantID,
        title: `已切换至：${target.name}`,
        remarks: `共 ${page.total || page.list.length} 条资源`,
        poster_url: first?.pic || undefined,
        description: `当前默认资源站已切换为「${target.name}」(${target.api})。返回首页或分类页即可浏览该站片库。`,
        playable: false,
      },
      description: `当前默认资源站已切换为「${target.name}」(${target.api})。`,
    };
  }
  const { site, vod, sources } = await loadDetailSources(variantID);
  const maxEp = sources.reduce((m, s) => Math.max(m, s.episodes.length), 0);
  return {
    card: toCard(site, vod),
    description: vod.content || undefined,
    current_episode_count: maxEp,
    total_episode_count: maxEp,
    episode_progress_text: vod.remarks || (maxEp > 0 ? `共 ${maxEp} 集` : undefined),
  };
}

export async function allEpisodes(variantID: string): Promise<EpisodeItem[]> {
  const { site, vod, sources } = await loadDetailSources(variantID);
  const primary = sources[0];
  if (!primary) return [];
  return primary.episodes.map((ep, idx) => ({
    id: `${site.key}_${vod.id}_${idx}`,
    number: idx + 1,
    track: primary.name,
    key: String(idx),
    title: ep.name,
    token: encodeEpisodeToken(site.key, vod.id, idx),
  }));
}

export async function episodes(
  variantID: string,
  offset: number,
  limit: number,
): Promise<EpisodePage> {
  const all = await allEpisodes(variantID);
  const start = Math.max(0, offset || 0);
  const lim = limit && limit > 0 ? limit : 50;
  const slice = all.slice(start, start + lim);
  return {
    episodes: slice,
    offset: start,
    limit: lim,
    total_count: all.length,
    has_more: start + slice.length < all.length,
  };
}

export async function resolveEpisode(episodeToken: string): Promise<EpisodeResolve> {
  const { siteKey, vodId, epIndex } = decodeEpisodeToken(episodeToken);
  const variantID = encodeVariantId(siteKey, vodId);
  const { site, vod, sources } = await loadDetailSources(variantID);
  const primaryCount = sources[0]?.episodes.length || 0;

  const lines: LineOption[] = [];
  for (let i = 0; i < sources.length; i++) {
    const src = sources[i];
    const ep = src.episodes[epIndex];
    if (!ep) continue;
    lines.push({
      id: `line_${i}`,
      provider_id: src.name,
      label: src.name,
      url: ep.url,
      url_kind: inferUrlKind(ep.url),
      resolve_required: false,
      preference_weight: sources.length - i,
    });
  }

  const epTitle = sources[0]?.episodes[epIndex]?.name || `第${epIndex + 1}集`;
  return {
    episode_id: `${site.key}_${vod.id}_${epIndex}`,
    episode_token: episodeToken,
    display_name: `${vod.title} - ${epTitle}`,
    episode_number: epIndex + 1,
    prev_episode_token: epIndex > 0 ? encodeEpisodeToken(site.key, vod.id, epIndex - 1) : undefined,
    next_episode_token:
      epIndex + 1 < primaryCount ? encodeEpisodeToken(site.key, vod.id, epIndex + 1) : undefined,
    lines,
  };
}

export async function resolveLine(ticket: string): Promise<LineOption> {
  const resolved = await resolveEpisode(ticket);
  if (!resolved.lines.length) {
    throw new Error("zycms: no lines available");
  }
  return resolved.lines[0];
}

export async function resolvePlayable(
  episodeToken: string,
  preferredProviderID: string,
): Promise<ResolvedStream> {
  const ep = await resolveEpisode(episodeToken);
  if (!ep.lines || ep.lines.length === 0) {
    throw new Error("zycms: no playback lines available");
  }
  const pref = trimStr(preferredProviderID).toLowerCase();
  const chosen =
    (pref &&
      ep.lines.find(
        (l) => l.id.toLowerCase() === pref || l.provider_id.toLowerCase() === pref || l.label.toLowerCase() === pref,
      )) ||
    ep.lines[0];

  return {
    stream_url: chosen.url,
    url_kind: chosen.url_kind,
    provider_id: chosen.provider_id,
    label: chosen.label,
    episode_id: ep.episode_id,
    episode_token: ep.episode_token,
    display_name: ep.display_name,
    next_episode_token: ep.next_episode_token,
    lines: ep.lines,
  };
}
