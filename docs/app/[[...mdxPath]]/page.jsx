import { generateStaticParamsFor, importPage } from 'nextra/pages'
import { useMDXComponents } from '../../mdx-components'
import dates from '../../note-dates.json'
import { siteUrl } from '../../site.mjs'

export const generateStaticParams = generateStaticParamsFor('mdxPath')

export async function generateMetadata({ params }) {
  const { mdxPath } = await params
  const page = await importPage(mdxPath)
  const { title, description } = page.metadata
  const path = mdxPath?.length ? `${mdxPath.join('/')}/` : ''
  const url = `${siteUrl}${path}`
  const images = [{
    url: `${siteUrl}thumb.png`,
    width: 2400,
    height: 1260,
    alt: 'maintainer — Keep the little things moving.',
  }]
  return {
    ...page.metadata,
    alternates: {
      canonical: url,
      types: {
        'text/markdown': url + 'index.md',
        'application/json': url + 'index.json',
        'application/rss+xml': siteUrl + 'feed.xml',
      },
    },
    openGraph: { title, description, url, siteName: 'maintainer', type: 'website', images },
    twitter: { card: 'summary_large_image', title, description, images },
  }
}

const Wrapper = useMDXComponents().wrapper

export default async function Page({ params }) {
  const resolvedParams = await params
  const { default: Content, toc, metadata, sourceCode } = await importPage(resolvedParams.mdxPath)

  const path = resolvedParams.mdxPath?.join('/') || ''
  const url = siteUrl + (path ? path + '/' : '')
  const version = path.match(/^changelog\/(v[\d.]+(?:-rc\d+)?)$/)?.[1]
  const date = dates[version]
  if (version && !date) throw new Error('Missing note date for ' + version)
  const product = {
    '@type': 'SoftwareApplication', name: 'maintainer', operatingSystem: 'macOS, Linux',
    applicationCategory: 'DeveloperApplication', sameAs: 'https://github.com/octomation/maintainer',
  }
  const data = {
    '@context': 'https://schema.org', url, description: metadata.description,
    ...(path ? { '@type': 'TechArticle', headline: metadata.title, about: product } : product),
    ...(version && { version, datePublished: date }),
  }

  return (
    <Wrapper toc={toc} metadata={metadata} sourceCode={sourceCode}>
      <script type="application/ld+json" dangerouslySetInnerHTML={{ __html: JSON.stringify(data).replaceAll('<', '\\u003c') }} />
      {date && <p>Note date: <time dateTime={date}>{date}</time></p>}
      <Content params={resolvedParams} />
      <p className="page-formats">
        <a href={url + 'index.md'}>Markdown</a> · <a href={url + 'index.json'}>JSON</a> · <a href={siteUrl + 'feed.xml'}>Release feed</a>
      </p>
    </Wrapper>
  )
}
