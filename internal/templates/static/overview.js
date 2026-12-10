document.addEventListener('DOMContentLoaded', () => {
    const {digestDate, readStatePrefix = ''} = document.body.dataset;
    const localStorageKey = `${readStatePrefix}readSubgroupSlugs_${digestDate}`;

    let readSlugs = new Set();
    let canPersist = true;

    const entries = document.querySelectorAll('.grouped-digests > section[data-slug]');

    const setViewed = (entry, viewed) => {
        entry.classList.toggle('viewed', viewed);
        const button = entry.querySelector('.mark-as-read-button');
        button.textContent = viewed ? 'Mark as unread' : 'Mark as read';
    };

    const setReadStatus = (entry, viewed) => {
        setViewed(entry, viewed);
        const slug = entry.dataset.slug;
        if (!slug) return;

        if (viewed) {
            readSlugs.add(slug);
        } else {
            readSlugs.delete(slug);
        }
        if (canPersist) {
            try {
                localStorage.setItem(localStorageKey, JSON.stringify([...readSlugs]));
            } catch {
                canPersist = false;
            }
        }
    };

    const applyReadStatus = () => {
        if (canPersist) {
            try {
                const slugs = JSON.parse(localStorage.getItem(localStorageKey));
                readSlugs = new Set(Array.isArray(slugs) ? slugs.filter(Boolean) : []);
            } catch {
                canPersist = false;
            }
        }
        entries.forEach(entry => setViewed(entry, readSlugs.has(entry.dataset.slug)));
    };

    applyReadStatus();

    window.addEventListener('pageshow', () => {
        applyReadStatus();
    });

    entries.forEach(entry => {
        const link = entry.querySelector('a.entry-link');
        const button = entry.querySelector('.mark-as-read-button');

        button.addEventListener('click', event => {
            event.stopPropagation();
            setReadStatus(entry, !entry.classList.contains('viewed'));
        });

        entry.addEventListener('click', event => {
            setReadStatus(entry, true);
            if (!event.target.closest('a.entry-link')) {
                window.location.href = link.href;
            }
        });
    });
});
