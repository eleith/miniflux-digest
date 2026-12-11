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
