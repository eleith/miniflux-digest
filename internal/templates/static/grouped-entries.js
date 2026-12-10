document.addEventListener('DOMContentLoaded', () => {
    const {readStatePrefix = ''} = document.body.dataset;
    const localStorageKey = `${readStatePrefix}readMinifluxEntryIDs`;

    const getReadEntryIDs = () => {
        const ids = localStorage.getItem(localStorageKey);
        return ids ? JSON.parse(ids) : [];
    };

    const addReadEntryID = (id) => {
        const ids = getReadEntryIDs();
        if (!ids.includes(id)) {
            ids.push(id);
            localStorage.setItem(localStorageKey, JSON.stringify(ids));
        }
    };

    const removeReadEntryID = (id) => {
        let ids = getReadEntryIDs();
        ids = ids.filter(i => i !== id);
        localStorage.setItem(localStorageKey, JSON.stringify(ids));
    };

    const entries = Array.from(document.querySelectorAll('section.entry'));
    let activeEntry = null;
    let lastActiveIndex = -1;
    let markAsReadTimer = null;
    let focusTimer = null;
    let lastScrollY = window.scrollY;

    function isEntryInReadingOrder(entry) {
        return !entry.classList.contains('entry-hidden') && !entry.closest('details.topic-section:not([open])');
    }

    function getReadableEntries() {
        return entries.filter(isEntryInReadingOrder);
    }

    function markAsRead(entry) {
        const readableEntries = getReadableEntries();
        const entryIndex = readableEntries.indexOf(entry);
        for (let i = 0; i < entryIndex; i++) {
            readableEntries[i].classList.add('viewed');
            addReadEntryID(readableEntries[i].dataset.entryId);
        }
    }

    function setActiveEntry(entry, preventScroll = false) {
        clearTimeout(markAsReadTimer);

        if (activeEntry) {
            activeEntry.classList.remove('active');
        }

        activeEntry = entry;

        if (activeEntry) {
            lastActiveIndex = entries.indexOf(activeEntry);
            activeEntry.classList.add('viewed'); // Mark as viewed immediately
            addReadEntryID(activeEntry.dataset.entryId);
            activeEntry.classList.add('active');
            if (!preventScroll) { // Only focus if not preventing scroll
                activeEntry.querySelector('summary')?.focus();
            }

            // Mark previous entries as read after a delay
            markAsReadTimer = setTimeout(() => {
                markAsRead(activeEntry);
            }, 1000);
        }
    }

    function navigate(direction) {
        if (direction === 'first' || direction === 'last' || lastActiveIndex < 0) {
            const readableEntries = getReadableEntries();
            if (readableEntries.length > 0) {
                const index = direction === 'last' ? readableEntries.length - 1 : 0;
                setActiveEntry(readableEntries[index]);
            }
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

    const observer = new IntersectionObserver((intersectionEntries) => {
        const scrollDirection = window.scrollY > lastScrollY ? 'down' : 'up';
        lastScrollY = window.scrollY;

        // Mark entries as viewed when they scroll out of view
        intersectionEntries.forEach(intersectionEntry => {
            const {
                target,
                isIntersecting,
                boundingClientRect
            } = intersectionEntry;
            if (isEntryInReadingOrder(target) && scrollDirection === 'down' && !isIntersecting && boundingClientRect.top < 0) {
                target.classList.add('viewed');
            }
        });

        // If we are scrolling up, do nothing with focus.
        if (scrollDirection === 'up') {
            return;
        }

        // Check if the active entry is still visible. If so, do nothing.
        if (activeEntry && isEntryInReadingOrder(activeEntry)) {
            const rect = activeEntry.getBoundingClientRect();
            if (rect.bottom > 0 && rect.top < window.innerHeight) {
                return;
            }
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

    }, {
        threshold: 0.0,
    });

    entries.forEach(entry => observer.observe(entry));
    document.querySelectorAll('details.topic-section').forEach(section => {
        section.addEventListener('toggle', () => {
            if (!section.open && activeEntry && section.contains(activeEntry)) {
                setActiveEntry(null);
            }
        });
    });

    // Restore read state from localStorage on page load
    const readEntryIDsOnLoad = getReadEntryIDs();
    entries.forEach(entry => {
        const entryId = entry.dataset.entryId;
        if (entryId && readEntryIDsOnLoad.includes(entryId)) {
            entry.classList.add('viewed');
        }
    });

    if (entries.length) {
        setActiveEntry(getReadableEntries()[0]);
    }

    document.addEventListener('click', (event) => {
        const target = event.target;
        const entry = target.closest('section.entry');

        if (entry && entry !== activeEntry) {
            setActiveEntry(entry);
        }
    });

    document.addEventListener('keydown', (event) => {
        if (['j', 'k', 'v', 'D', 'U', 'V'].includes(event.key)) {
            event.preventDefault();

            switch (event.key) {
                case 'j':
                    navigate('next');
                    break;
                case 'k':
                    navigate('prev');
                    break;
                case 'U':
                    navigate('last');
                    break;
                case 'D':
                    navigate('first');
                    break;
                case 'V':
                    if (activeEntry && isEntryInReadingOrder(activeEntry)) {
                        const link = activeEntry.querySelector('a[data-link-internal]');
                        if (link && link.href) window.open(link.href, '_blank');
                    }
                    break;
                case 'v':
                    if (activeEntry && isEntryInReadingOrder(activeEntry)) {
                        const link = activeEntry.querySelector('a[data-link-external]');
                        if (link && link.href) window.open(link.href, '_blank');
                    }
                    break;
            }
        }
    });
});