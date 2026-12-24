(function () {
    const body = document.body;
    const n = parseInt(body.dataset.slide, 10);
    const total = parseInt(body.dataset.total, 10);
    const prev = body.dataset.prev || null;
    const next = body.dataset.next || null;

    // progress bar
    const bar = document.createElement("div");
    bar.className = "progress-bar";
    bar.style.width = `${(n / total) * 100}%`;
    document.body.appendChild(bar);

    function go(url) {
        if (url) window.location.href = url;
    }

    document.addEventListener("keydown", (e) => {
        if (["ArrowRight", "ArrowDown", "PageDown", " "].includes(e.key)) {
            e.preventDefault();
            go(next);
        } else if (["ArrowLeft", "ArrowUp", "PageUp"].includes(e.key)) {
            e.preventDefault();
            go(prev);
        } else if (e.key === "Home") {
            go(body.dataset.first || null);
        } else if (e.key === "End") {
            go(body.dataset.last || null);
        } else if (e.key === "f" || e.key === "F") {
            if (!document.fullscreenElement) document.documentElement.requestFullscreen();
            else document.exitFullscreen();
        }
    });

    // click left third / right third of screen to navigate (ignore clicks on links/buttons)
    document.addEventListener("click", (e) => {
        if (e.target.closest("a, button, .nav-btn")) return;
        const x = e.clientX / window.innerWidth;
        if (x < 0.25) go(prev);
        else if (x > 0.75) go(next);
    });
})();
