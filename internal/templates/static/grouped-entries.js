document.addEventListener('DOMContentLoaded', () => {
    const history = visitHistory('entries');
    const entries = Array.from(document.querySelectorAll('section.entry[data-entry-id]'));
    let activeEntry = null;
    let lastActiveIndex = -1;
    let lastScrollY = window.scrollY;

    visitHistory('topics').add(window.location.pathname);

    function showVisits() {
        entries.forEach(entry => {
            showVisit(entry, entry.querySelector('summary.entry'), history.has(entry.dataset.entryId));
        });
    }

    function markEntryVisited(entry) {
        history.add(entry.dataset.entryId);
        showVisit(entry, entry.querySelector('summary.entry'), true);
    }

    function isEntryInReadingOrder(entry) {
        return !entry.classList.contains('entry-hidden') && !entry.closest('details.topic-section:not([open])');
    }

    function getReadableEntries() {
        return entries.filter(isEntryInReadingOrder);
    }

    function setActiveEntry(entry, preventScroll = false) {
        activeEntry?.classList.remove('active');
        activeEntry = entry;
        if (!entry) return;

        lastActiveIndex = entries.indexOf(entry);
        entry.classList.add('active');
        if (!preventScroll) entry.querySelector('summary')?.focus();
    }

    function navigate(direction) {
        if (direction === 'first' || direction === 'last' || lastActiveIndex < 0) {
            const readableEntries = getReadableEntries();
            const index = direction === 'last' ? readableEntries.length - 1 : 0;
            if (readableEntries.length > 0) setActiveEntry(readableEntries[index]);
            return;
        }

        const step = direction === 'next' ? 1 : -1;
        for (let i = lastActiveIndex + step; i >= 0 && i < entries.length; i += step) {
            if (isEntryInReadingOrder(entries[i])) {
                setActiveEntry(entries[i]);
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

        for (let i = lastActiveIndex + 1; i < entries.length; i++) {
            const entry = entries[i];
            if (!isEntryInReadingOrder(entry)) continue;

            const rect = entry.getBoundingClientRect();
            if (rect.top >= 0 && rect.top < window.innerHeight) {
                setActiveEntry(entry, true);
                return;
            }
        }
    });

    entries.forEach(entry => {
        observer.observe(entry);
        entry.querySelector('details.entry').addEventListener('toggle', event => {
            if (event.currentTarget.open) markEntryVisited(entry);
        });
    });
    document.querySelectorAll('details.topic-section').forEach(section => {
        section.addEventListener('toggle', () => {
            if (!section.open && activeEntry && section.contains(activeEntry)) {
                setActiveEntry(null);
            }
        });
    });

    showVisits();
    window.addEventListener('pageshow', showVisits);
    window.addEventListener('storage', showVisits);
    setActiveEntry(getReadableEntries()[0]);

    function handleEntryClick(event) {
        if (event.defaultPrevented || (event.type === 'auxclick' && event.button !== 1)) return;
        const entry = event.target.closest('section.entry[data-entry-id]');
        if (!entry) return;

        if (event.target.closest('a[href]')) markEntryVisited(entry);
        if (event.type === 'click' && entry !== activeEntry) setActiveEntry(entry);
    }

    document.addEventListener('click', handleEntryClick);
    document.addEventListener('auxclick', handleEntryClick);

    function openActiveLink(attribute) {
        if (activeEntry && isEntryInReadingOrder(activeEntry)) {
            activeEntry.querySelector(`a[${attribute}]`)?.click();
        }
    }

    document.addEventListener('keydown', event => {
        if (event.defaultPrevented || event.ctrlKey || event.metaKey || event.altKey) return;
        if (event.target.isContentEditable || event.target.closest?.('input, textarea, select')) return;
        if (event.repeat && (event.key === 'v' || event.key === 'V')) return;

        switch (event.key) {
            case 'j':
                event.preventDefault();
                navigate('next');
                break;
            case 'k':
                event.preventDefault();
                navigate('prev');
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
                event.preventDefault();
                openActiveLink('data-link-internal');
                break;
            case 'v':
                event.preventDefault();
                openActiveLink('data-link-external');
                break;
        }
    });
});
