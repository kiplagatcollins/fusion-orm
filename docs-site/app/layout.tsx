import { RootProvider } from 'fumadocs-ui/provider/next';
import './global.css';
import { Inter } from 'next/font/google';
import type { Metadata } from 'next';

const inter = Inter({
  subsets: ['latin'],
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
    <html lang="en" className={inter.className} suppressHydrationWarning>
      <body className="flex flex-col min-h-screen">
        <RootProvider>{children}</RootProvider>
      </body>
    </html>
  );
}
