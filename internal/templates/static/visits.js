const articleCardSelector = 'section.entry[data-entry-id]';
const articleTitleSelector = 'summary.article-title';

function observeArticleVisits(container, markVisited) {
    function markContainingCard(target) {
        const card = target.closest(articleCardSelector);
        if (card) markVisited(card);
    }

    container.addEventListener('toggle', event => {
        if (event.target.matches('details.article-disclosure[open]')) markContainingCard(event.target);
    }, true);

    function handleLink(event) {
        if (event.defaultPrevented || (event.type === 'auxclick' && event.button !== 1)) return;
        if (event.target.closest('a[href]')) markContainingCard(event.target);
    }

    container.addEventListener('click', handleLink);
    container.addEventListener('auxclick', handleLink);
}

function visitHistory(kind) {
    const {visitStatePrefix = ''} = document.body.dataset;
    const keyPrefix = `${visitStatePrefix}digestVisits:${kind}:`;
    const unsavedVisits = new Set();

    function has(id) {
        if (unsavedVisits.has(id)) return true;
        try {
            return localStorage.getItem(keyPrefix + id) === '1';
        } catch {
            return false;
        }
    }

    function add(id) {
        try {
            localStorage.setItem(keyPrefix + id, '1');
            unsavedVisits.delete(id);
        } catch {
            unsavedVisits.add(id);
        }
    }

    return {has, add};
}

function showVisit(entry, control, visited) {
    entry.classList.toggle('visited', visited);
    if (visited) {
        control.setAttribute('aria-description', 'Visited');
    } else {
        control.removeAttribute('aria-description');
    }
}
