import { RootProvider } from 'fumadocs-ui/provider/next';
import './global.css';
import { Hanken_Grotesk, Outfit, Red_Hat_Mono } from 'next/font/google';
import type { Metadata } from 'next';

const outfit = Outfit({
  subsets: ['latin'],
  weight: ['600', '700'],
  variable: '--font-outfit',
  display: 'swap',
});

const hanken = Hanken_Grotesk({
  subsets: ['latin'],
  weight: ['400', '500', '600'],
  variable: '--font-hanken',
  display: 'swap',
});

const redHatMono = Red_Hat_Mono({
  subsets: ['latin'],
  weight: ['400', '500'],
  variable: '--font-red-hat-mono',
  display: 'swap',
});

export const metadata: Metadata = {
  metadataBase: new URL('https://fusion-orm.dev'),
  title: {
    default: 'fusion-orm',
    template: '%s — fusion-orm',
  },
  description:
    'Documentation for fusion-orm: a Go ORM pairing a SQL-first query engine with a fluent chaining API, a callback pipeline, and first-class generics.',
};

export default function Layout({ children }: LayoutProps<'/'>) {
  return (
    <html
      lang="en"
      className={`${outfit.variable} ${hanken.variable} ${redHatMono.variable}`}
      suppressHydrationWarning
    >
      <body className="flex flex-col min-h-screen font-sans">
        <RootProvider>{children}</RootProvider>
      </body>
    </html>
  );
}
