document.addEventListener('DOMContentLoaded', () => {
    const history = visitHistory('entries');
    const reader = document.querySelector('.entries');
    const entries = Array.from(reader.querySelectorAll(articleCardSelector));
    let activeEntry = null;
    let readingPositionIndex = -1;
    let lastScrollY = window.scrollY;

    visitHistory('topics').add(window.location.pathname);

    function showVisits() {
        entries.forEach(entry => {
            showVisit(entry, entry.querySelector(articleTitleSelector), history.has(entry.dataset.entryId));
        });
    }

    function markEntryVisited(entry) {
        history.add(entry.dataset.entryId);
        showVisit(entry, entry.querySelector(articleTitleSelector), true);
    }

    function isEntryInReadingOrder(entry) {
        return !entry.classList.contains('entry-hidden') && !entry.closest('details.topic-section:not([open])');
    }

    function getReadableEntries() {
        return entries.filter(isEntryInReadingOrder);
    }

    function clearActiveEntry() {
        activeEntry?.classList.remove('active');
        activeEntry = null;
    }

    function setActiveEntry(entry, {moveFocus = false} = {}) {
        clearActiveEntry();
        if (!entry) return;

        activeEntry = entry;
        readingPositionIndex = entries.indexOf(entry);
        entry.classList.add('active');
        if (moveFocus) entry.querySelector(articleTitleSelector)?.focus();
    }

    function navigate(direction, focusedEntry) {
        const currentIndex = focusedEntry ? entries.indexOf(focusedEntry) : readingPositionIndex;
        if (direction === 'first' || direction === 'last' || currentIndex < 0) {
            const readableEntries = getReadableEntries();
            const index = direction === 'last' ? readableEntries.length - 1 : 0;
            if (readableEntries.length > 0) setActiveEntry(readableEntries[index], {moveFocus: true});
            return;
        }

        const step = direction === 'next' ? 1 : -1;
        for (let i = currentIndex + step; i >= 0 && i < entries.length; i += step) {
            if (isEntryInReadingOrder(entries[i])) {
                setActiveEntry(entries[i], {moveFocus: true});
                return;
            }
        }
    }

    const observer = new IntersectionObserver(() => {
        const scrolledDown = window.scrollY > lastScrollY;
        lastScrollY = window.scrollY;
        if (!scrolledDown) return;

        if (activeEntry && isEntryInReadingOrder(activeEntry)) {
            const rect = activeEntry.getBoundingClientRect();
            if (rect.bottom > 0 && rect.top < window.innerHeight) return;
        }

        for (let i = readingPositionIndex + 1; i < entries.length; i++) {
            const entry = entries[i];
            if (!isEntryInReadingOrder(entry)) continue;

            const rect = entry.getBoundingClientRect();
            if (rect.top >= 0 && rect.top < window.innerHeight) {
                setActiveEntry(entry);
                return;
            }
        }
    });

    entries.forEach(entry => observer.observe(entry));
    observeArticleVisits(reader, markEntryVisited);
    document.querySelectorAll('details.topic-section').forEach(section => {
        section.addEventListener('toggle', () => {
            if (!section.open && activeEntry && section.contains(activeEntry)) {
                clearActiveEntry();
            }
        });
    });

    showVisits();
    window.addEventListener('pageshow', showVisits);
    window.addEventListener('storage', showVisits);
    setActiveEntry(getReadableEntries()[0]);

    reader.addEventListener('click', event => {
        if (event.defaultPrevented) return;
        const entry = event.target.closest(articleCardSelector);
        if (entry && entry !== activeEntry) setActiveEntry(entry);
    });

    reader.addEventListener('keydown', event => {
        if (event.defaultPrevented || event.ctrlKey || event.metaKey || event.altKey) return;
        if (event.target.isContentEditable || event.target.closest('input, textarea, select')) return;

        const focusedEntry = event.target.closest(articleCardSelector);
        switch (event.key) {
            case 'j':
                event.preventDefault();
                navigate('next', focusedEntry);
                break;
            case 'k':
                event.preventDefault();
                navigate('prev', focusedEntry);
                break;
            case 'U':
                event.preventDefault();
                navigate('last');
                break;
            case 'D':
                event.preventDefault();
                navigate('first');
                break;
            case 'V':
            case 'v': {
                if (event.repeat) return;
                const entry = focusedEntry ?? activeEntry;
                if (!entry || !isEntryInReadingOrder(entry)) return;
                const attribute = event.key === 'V' ? 'data-link-source' : 'data-link-permalink';
                const link = entry.querySelector(`a[${attribute}]`);
                if (!link) return;
                event.preventDefault();
                link.click();
                break;
            }
        }
    });
});
