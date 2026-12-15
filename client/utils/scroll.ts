// ページ本体は window ではなくレイアウトの <main> の中でスクロールするため、
// window.scrollTo では先頭に戻らない。先頭へ戻すときはこれを使う。
export const PAGE_SCROLLER_ID = 'app-main';

export const scrollPageToTop = () => {
  document.getElementById(PAGE_SCROLLER_ID)?.scrollTo({ top: 0, behavior: 'auto' });
};
