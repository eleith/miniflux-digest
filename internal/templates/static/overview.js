document.addEventListener('DOMContentLoaded', () => {
    const history = visitHistory('topics');
    const links = document.querySelectorAll('.entry-card-link');

    function showVisits() {
        links.forEach(link => {
            showVisit(link.closest('section.entry'), link, history.has(link.pathname));
        });
    }

    showVisits();
    window.addEventListener('pageshow', showVisits);
    window.addEventListener('storage', showVisits);
});
