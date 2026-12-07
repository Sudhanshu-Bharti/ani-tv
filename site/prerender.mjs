// Bakes the page into index.html so it reads without JavaScript and in link previews.
import { readFileSync, writeFileSync } from 'node:fs';
import { createElement } from 'react';
import { renderToString } from 'react-dom/server';
import App from './.ssr/App.js';

const file = 'dist/index.html', page = readFileSync(file, 'utf8');
if (!page.includes('<!--app-->')) throw new Error('index.html lost its <!--app--> marker');
writeFileSync(file, page.replace('<!--app-->', () => renderToString(createElement(App))));
