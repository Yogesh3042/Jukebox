const params = new URLSearchParams(window.location.search);

const partyCode = (
    params.get("code") || ""
).trim().toUpperCase();

const session = JSON.parse(
    localStorage.getItem("jukebox_session") || "null"
);

let currentSong = null;
let youtubePlayer = null;
let youtubeReady = false;

let currentRenderedSongID = null;

let progressTimer = null;
let polling = false;
let advanceInFlight = false;

const $ = id => document.getElementById(id);

if (!partyCode || !session) {
    window.location.href = "/";
}

$("partyCode").textContent = partyCode;

const creatorToggleButton =
    $("creatorToggleBtn");

function updateCreatorToggle(isCreator) {

    if (!creatorToggleButton) {
        return;
    }

    if (isCreator) {
        creatorToggleButton.classList.remove(
            "d-none"
        );
    } else {
        creatorToggleButton.classList.add(
            "d-none"
        );
    }
}

updateCreatorToggle(
    session?.is_creator === true
);

async function openCreatorToggle() {

    if (!session?.is_creator) {
        return;
    }

    creatorToggleButton.disabled = true;

    try {

        const response = await fetch(
            `/api/parties/${partyCode}/toggle`,
            {
                method: "POST",
                headers: {
                    "Content-Type":
                        "application/json"
                },
                body: JSON.stringify({
                    session_id:
                        session.session_id
                })
            }
        );

        if (!response.ok) {
            throw new Error(
                await response.text()
            );
        }

        const data =
            await response.json();

        window.location.href =
            `/player.html?code=${encodeURIComponent(partyCode)}`;

    } catch (error) {

        console.error(
            "[Jukebox] toggle failed:",
            error
        );

        alert(
            error.message ||
            "Unable to open sample page."
        );

        creatorToggleButton.disabled = false;
    }
}

if (creatorToggleButton) {
    creatorToggleButton.addEventListener(
        "click",
        openCreatorToggle
    );
}


/* =========================================================
   YOUTUBE API
========================================================= */

window.onYouTubeIframeAPIReady = function () {

    console.log("[Jukebox] YouTube API ready");

    youtubeReady = true;

    if (currentSong) {
        createYouTubePlayer(currentSong);
    }
};


/* =========================================================
   HELPERS
========================================================= */

function escapeHTML(value) {

    const div = document.createElement("div");

    div.textContent = value ?? "";

    return div.innerHTML;
}


function escapeAttr(value) {

    return escapeHTML(value)
        .replace(/"/g, "&quot;");
}


function formatTime(seconds) {

    seconds = Math.max(
        0,
        Math.floor(Number(seconds) || 0)
    );

    const minutes = Math.floor(
        seconds / 60
    );

    const remaining = seconds % 60;

    return `${minutes}:${String(
        remaining
    ).padStart(2, "0")}`;
}


function serverPlaybackPosition(song) {

    if (!song) {
        return 0;
    }

    const position = Number(
        song.playback_position_seconds || 0
    );

    if (!Number.isFinite(position)) {
        return 0;
    }

    return Math.max(0, position);
}


function updateSync(text) {

    const element = $("syncStatus");

    if (element) {
        element.textContent = text;
    }
}


/* =========================================================
   PARTY STATE
========================================================= */

async function loadParty() {

    if (polling) {
        return;
    }

    polling = true;

    try {

        const response = await fetch(
            `/api/parties/${partyCode}`,
            {
                cache: "no-store"
            }
        );

        if (!response.ok) {
            throw new Error(
                `HTTP ${response.status}`
            );
        }

        const data = await response.json();

        const nextSong =
            data.current_song || null;

        /*
         * Current song changed.
         */
        if (
            nextSong?.id !==
            currentSong?.id
        ) {

            currentSong = nextSong;

            renderCurrentSong(
                nextSong
            );

        } else if (nextSong) {

            /*
             * Same song.

             * Update vote count and
             * playback state without
             * recreating YouTube.
             */

            currentSong = nextSong;

            updateCurrentSongUI(
                nextSong
            );

            synchronizePlayback(
                nextSong
            );
        }

        if (!nextSong && currentSong) {

            currentSong = null;

            destroyYouTubePlayer();

            renderNothingPlaying();
        }

        renderQueue(
            data.queue || []
        );

        if (nextSong) {

            const position =
                serverPlaybackPosition(
                    nextSong
                );

            updateSync(
                nextSong.status === "paused"
                    ? `PAUSED · ${formatTime(position)}`
                    : `LIVE · ${formatTime(position)}`
            );

        } else {

            updateSync(
                "Waiting for a song"
            );
        }

    } catch (error) {

        console.error(
            "[Jukebox] loadParty failed:",
            error
        );

        updateSync(
            "Connection retrying…"
        );

    } finally {

        polling = false;
    }
}


/* =========================================================
   CURRENT SONG
========================================================= */

function renderNothingPlaying() {

    $("player").innerHTML = `
        <div class="player-empty">
            🎵
            <span>Nothing playing</span>
        </div>
    `;

    $("currentTitle").textContent =
        "Nothing playing";

    $("currentVoteScore").textContent =
        "0 votes";

    $("currentVoteControls").innerHTML = "";

    stopProgress();
}


function renderCurrentSong(song) {

    if (!song) {
        renderNothingPlaying();
        return;
    }

    currentRenderedSongID =
        song.id;

    const position =
        serverPlaybackPosition(song);

    $("currentTitle").textContent =
        song.title;

    $("currentVoteScore").textContent =
        `${song.vote_score || 0} votes`;

    $("currentVoteControls").innerHTML =
        currentVoteButtons(song);

    /*
     * IMPORTANT:
     * Do NOT replace #player.innerHTML here.
     *
     * #hiddenYoutubePlayer is created in party.html and must
     * survive every current-song render.
     *
     * Only replace the visual player content.
     */
    const player =
        $("player");

    const youtubeHost =
        $("hiddenYoutubePlayer");

    if (!youtubeHost) {
        console.error(
            "[Jukebox] hiddenYoutubePlayer missing before render"
        );
        return;
    }

    /*
     * Remove the previous visual player while preserving
     * the YouTube host.
     */
    player
        .querySelectorAll(".jukebox-player")
        .forEach(element => element.remove());

    const visualPlayer =
        document.createElement("div");

    visualPlayer.className =
        "jukebox-player";

    visualPlayer.innerHTML = `

        <div class="jukebox-artwork">

            <img
                src="${escapeAttr(
                    song.thumbnail_url || ""
                )}"
                alt="${escapeAttr(
                    song.title
                )}"
            >

            <div class="jukebox-overlay"></div>

            <button
                id="mainPlayButton"
                class="main-play-button"
                type="button"
            >
                ${
                    song.status === "paused"
                        ? "▶"
                        : "❚❚"
                }
            </button>

        </div>

        <div class="jukebox-controls">

            <div class="jukebox-time-row">

                <span id="currentTime">
                    ${formatTime(position)}
                </span>

                <span id="durationTime">
                    ${formatTime(
                        song.duration_seconds
                    )}
                </span>

            </div>

            <input
                id="progressBar"
                class="jukebox-progress"
                type="range"
                min="0"
                max="100"
                value="0"
                step="0.1"
            >

            <div class="jukebox-bottom-controls">

                <button
                    id="playPauseButton"
                    class="jukebox-control-button"
                    type="button"
                >
                    ${
                        song.status === "paused"
                            ? "▶"
                            : "❚❚"
                    }
                </button>

                <div class="jukebox-song-status">

                    <span class="status-dot"></span>

                    <span id="playbackStatus">
                        ${
                            song.status === "paused"
                                ? "Paused"
                                : "Playing"
                        }
                    </span>

                </div>

                <button
                    id="muteButton"
                    class="jukebox-control-button"
                    type="button"
                >
                    🔊
                </button>

            </div>

        </div>
    `;

    /*
     * Insert the visual player before the YouTube host.
     */
    player.insertBefore(
        visualPlayer,
        youtubeHost
    );

    $("mainPlayButton")
        .addEventListener(
            "click",
            togglePlayPause
        );

    $("playPauseButton")
        .addEventListener(
            "click",
            togglePlayPause
        );

    $("muteButton")
        .addEventListener(
            "click",
            toggleMute
        );

    $("progressBar")
        .addEventListener(
            "input",
            seekPlayer
        );

    createYouTubePlayer(song);
}

function updateCurrentSongUI(song) {

    $("currentTitle").textContent =
        song.title;

    $("currentVoteScore").textContent =
        `${song.vote_score || 0} votes`;

    $("currentVoteControls").innerHTML =
        currentVoteButtons(song);

    const status =
        $("playbackStatus");

    if (status) {

        status.textContent =
            song.status === "paused"
                ? "Paused"
                : "Playing";
    }

    updatePlayButtons(
        song.status !== "paused"
    );
}


function currentVoteButtons(song) {

    return `

        <span class="current-vote-label">
            ${song.vote_score || 0} votes
        </span>

        <button
            class="btn btn-sm btn-outline-success"
            onclick="vote('${song.id}', 1)"
            type="button"
        >
            👍
        </button>

        <button
            class="btn btn-sm btn-outline-danger"
            onclick="vote('${song.id}', -1)"
            type="button"
        >
            👎
        </button>

    `;
}


/* =========================================================
   YOUTUBE PLAYER
========================================================= */

function createYouTubePlayer(song) {

    if (!song) {
        return;
    }

    if (!youtubeReady) {

        console.log(
            "[Jukebox] Waiting for YouTube API"
        );

        return;
    }

    destroyYouTubePlayer();

    const host =
        $("hiddenYoutubePlayer");

    if (!host) {

        console.error(
            "[Jukebox] hiddenYoutubePlayer missing"
        );

        return;
    }

    host.innerHTML =
        '<div id="ytAudioPlayer"></div>';

    const startPosition =
        serverPlaybackPosition(song);

    youtubePlayer =
        new YT.Player(
            "ytAudioPlayer",
            {

                width: "200",
                height: "200",

                videoId:
                    song.youtube_video_id,

                playerVars: {

                    autoplay: 0,

                    controls: 0,

                    disablekb: 1,

                    fs: 0,

                    playsinline: 1,

                    rel: 0,

                    enablejsapi: 1,

                    origin:
                        window.location.origin,

                    widget_referrer:
                        window.location.href,

                    start:
                        Math.floor(
                            startPosition
                        )
                },

                events: {

                    onReady: function () {

                        console.log(
                            "[Jukebox] Player ready",
                            song.youtube_video_id
                        );

                        youtubeReady = true;

                        const volume =
                            $("volumeBar");

                        if (volume) {

                            youtubePlayer.setVolume(
                                Number(
                                    volume.value
                                )
                            );
                        }

                        const target =
                            serverPlaybackPosition(
                                currentSong
                            );

                        if (
                            target > 0 &&
                            typeof youtubePlayer.seekTo ===
                                "function"
                        ) {

                            youtubePlayer.seekTo(
                                target,
                                true
                            );
                        }

                        updateDuration(
                            youtubePlayer.getDuration()
                        );

                        /*
                         * Party already says this song
                         * is playing.
                         *
                         * Start automatically.
                         */
                        if (
                            currentSong &&
                            currentSong.status ===
                                "playing"
                        ) {

                            youtubePlayer.playVideo();

                        } else {

                            setPlaybackStatus(
                                "Paused"
                            );

                            updatePlayButtons(
                                false
                            );
                        }

                        startProgressUpdater();
                    },

                    onStateChange:
                        handleYouTubeStateChange,

                    onError: function (
                        event
                    ) {

                        console.error(
                            "[Jukebox] YouTube error:",
                            event.data
                        );

                        setPlaybackStatus(
                            "Playback unavailable"
                        );
                    },

                    onAutoplayBlocked:
                        function () {

                            console.warn(
                                "[Jukebox] Autoplay blocked"
                            );

                            setPlaybackStatus(
                                "Press Play"
                            );

                            updatePlayButtons(
                                false
                            );
                        }
                }
            }
        );
}


function destroyYouTubePlayer() {

    stopProgress();

    if (youtubePlayer) {

        try {

            youtubePlayer.destroy();

        } catch (error) {

            console.warn(
                "[Jukebox] destroy player failed:",
                error
            );
        }
    }

    youtubePlayer = null;
}


/* =========================================================
   PARTY-WIDE PLAY / PAUSE
========================================================= */

async function togglePlayPause() {

    if (!currentSong) {
        return;
    }

    if (!youtubePlayer) {

        createYouTubePlayer(
            currentSong
        );

        return;
    }

    const state =
        youtubePlayer.getPlayerState();

    /*
     * Local state is used only to determine
     * which backend action to request.
     *
     * Backend becomes the source of truth.
     */

    if (
        state === YT.PlayerState.PLAYING ||
        currentSong.status === "playing"
    ) {

        await setPartyPlayback(
            "pause"
        );

    } else {

        await setPartyPlayback(
            "resume"
        );
    }
}


async function setPartyPlayback(
    action
) {

    if (!currentSong) {
        return;
    }

    try {

        setPlaybackStatus(
            action === "pause"
                ? "Pausing..."
                : "Resuming..."
        );

        const response =
            await fetch(
                `/api/parties/${partyCode}/playback`,
                {
                    method: "POST",

                    headers: {
                        "Content-Type":
                            "application/json"
                    },

                    body: JSON.stringify({
                        song_id:
                            currentSong.id,

                        action:
                            action
                    })
                }
            );

        if (!response.ok) {

            console.error(
                "[Jukebox] playback request failed:",
                await response.text()
            );

            return;
        }

        /*
         * Immediately reload server state.
         */
        await loadParty();

    } catch (error) {

        console.error(
            "[Jukebox] playback error:",
            error
        );
    }
}


/* =========================================================
   SERVER -> LOCAL PLAYBACK SYNC
========================================================= */

function synchronizePlayback(song) {

    if (
        !youtubePlayer ||
        !youtubeReady
    ) {
        return;
    }

    const serverPosition =
        serverPlaybackPosition(song);

    const state =
        youtubePlayer.getPlayerState();

    /*
     * Server says PAUSED.
     */
    if (song.status === "paused") {

        if (
            state === YT.PlayerState.PLAYING ||
            state === YT.PlayerState.BUFFERING
        ) {

            youtubePlayer.pauseVideo();
        }

        const localPosition =
            youtubePlayer.getCurrentTime();

        if (
            Math.abs(
                localPosition -
                serverPosition
            ) > 2
        ) {

            youtubePlayer.seekTo(
                serverPosition,
                true
            );

            youtubePlayer.pauseVideo();
        }

        updatePlayButtons(false);

        setPlaybackStatus("Paused");

        return;
    }

    /*
     * Server says PLAYING.
     */
    if (song.status === "playing") {

        const localPosition =
            youtubePlayer.getCurrentTime();

        /*
         * Only correct position if the
         * clients drift significantly.
         */
        if (
            Math.abs(
                localPosition -
                serverPosition
            ) > 3
        ) {

            youtubePlayer.seekTo(
                serverPosition,
                true
            );
        }

        if (
            state !== YT.PlayerState.PLAYING &&
            state !== YT.PlayerState.BUFFERING
        ) {

            youtubePlayer.playVideo();
        }

        updatePlayButtons(true);

        setPlaybackStatus("Playing");
    }
}


/* =========================================================
   YOUTUBE STATE
========================================================= */

function handleYouTubeStateChange(
    event
) {

    if (!window.YT) {
        return;
    }

    switch (event.data) {

        case YT.PlayerState.PLAYING:

            updatePlayButtons(true);

            setPlaybackStatus(
                "Playing"
            );

            startProgressUpdater();

            break;


        case YT.PlayerState.BUFFERING:

            setPlaybackStatus(
                "Buffering..."
            );

            break;


        case YT.PlayerState.PAUSED:

            /*
             * IMPORTANT:
             *
             * Do NOT directly change the backend
             * here unless this was caused by the
             * user's party control.
             *
             * Server polling controls synchronization.
             */

            updatePlayButtons(false);

            break;


        case YT.PlayerState.ENDED:

            updatePlayButtons(false);

            setPlaybackStatus(
                "Finished"
            );

            advanceCurrentSong();

            break;
    }
}


/* =========================================================
   PROGRESS
========================================================= */

function startProgressUpdater() {

    if (progressTimer) {
        return;
    }

    progressTimer =
        setInterval(
            function () {

                if (
                    !youtubePlayer ||
                    !youtubeReady
                ) {
                    return;
                }

                const current =
                    youtubePlayer.getCurrentTime();

                const duration =
                    youtubePlayer.getDuration();

                if (
                    !Number.isFinite(
                        current
                    ) ||
                    !Number.isFinite(
                        duration
                    ) ||
                    duration <= 0
                ) {
                    return;
                }

                const progress =
                    (
                        current /
                        duration
                    ) * 100;

                const progressBar =
                    $("progressBar");

                if (progressBar) {

                    progressBar.value =
                        progress;
                }

                const currentTime =
                    $("currentTime");

                if (currentTime) {

                    currentTime.textContent =
                        formatTime(current);
                }

            },
            500
        );
}


function stopProgress() {

    if (progressTimer) {

        clearInterval(
            progressTimer
        );

        progressTimer = null;
    }
}


function updateDuration(
    duration
) {

    if (
        !Number.isFinite(duration) ||
        duration <= 0
    ) {
        return;
    }

    const element =
        $("durationTime");

    if (element) {

        element.textContent =
            formatTime(duration);
    }
}


function updatePlayButtons(
    playing
) {

    const main =
        $("mainPlayButton");

    const button =
        $("playPauseButton");

    if (main) {

        main.textContent =
            playing ? "❚❚" : "▶";
    }

    if (button) {

        button.textContent =
            playing ? "❚❚" : "▶";
    }
}


function setPlaybackStatus(
    text
) {

    const element =
        $("playbackStatus");

    if (element) {

        element.textContent =
            text;
    }
}


/* =========================================================
   SEEK
========================================================= */

function seekPlayer(event) {

    if (
        !youtubePlayer ||
        !youtubeReady
    ) {
        return;
    }

    const duration =
        youtubePlayer.getDuration();

    if (!duration) {
        return;
    }

    const percentage =
        Number(
            event.target.value
        );

    const target =
        duration *
        (percentage / 100);

    youtubePlayer.seekTo(
        target,
        true
    );
}


/* =========================================================
   MUTE / VOLUME
========================================================= */

function toggleMute() {

    if (
        !youtubePlayer ||
        !youtubeReady
    ) {
        return;
    }

    const button =
        $("muteButton");

    if (
        youtubePlayer.isMuted()
    ) {

        youtubePlayer.unMute();

        if (button) {
            button.textContent =
                "🔊";
        }

    } else {

        youtubePlayer.mute();

        if (button) {
            button.textContent =
                "🔇";
        }
    }
}


const volumeBar =
    $("volumeBar");

if (volumeBar) {

    volumeBar.addEventListener(
        "input",
        function (event) {

            if (
                youtubePlayer &&
                youtubeReady
            ) {

                youtubePlayer.setVolume(
                    Number(
                        event.target.value
                    )
                );
            }
        }
    );
}


/* =========================================================
   NEXT SONG
========================================================= */

async function advanceCurrentSong() {

    if (
        advanceInFlight ||
        !currentSong
    ) {
        return;
    }

    advanceInFlight = true;

    try {

        const response =
            await fetch(
                `/api/parties/${partyCode}/next`,
                {
                    method: "POST",

                    headers: {
                        "Content-Type":
                            "application/json"
                    }
                }
            );

        if (!response.ok) {

            console.error(
                "[Jukebox] advance failed:",
                await response.text()
            );

            return;
        }

        await loadParty();

    } catch (error) {

        console.error(
            "[Jukebox] advance error:",
            error
        );

    } finally {

        advanceInFlight = false;
    }
}


/* =========================================================
   QUEUE
========================================================= */

function renderQueue(queue) {

    const element =
        $("queue");

    $("queueCount").textContent =
        queue.length;

    if (!queue.length) {

        element.innerHTML = `
            <div class="empty-state">
                Queue is empty
            </div>
        `;

        return;
    }

    element.innerHTML =
        queue.map(
            song => `

                <div class="queue-item">

                    <img
                        src="${escapeAttr(
                            song.thumbnail_url || ""
                        )}"
                        class="song-thumbnail"
                        alt=""
                    >

                    <div class="queue-song-body">

                        <div
                            class="queue-song-title"
                        >
                            ${escapeHTML(
                                song.title
                            )}
                        </div>

                        <div
                            class="queue-song-meta"
                        >
                            <span>
                                ${
                                    song.vote_score || 0
                                }
                                votes
                            </span>
                        </div>

                    </div>

                    <div
                        class="queue-vote-controls"
                    >

                        <button
                            class="btn btn-sm btn-outline-success"
                            onclick="vote('${song.id}', 1)"
                            type="button"
                        >
                            👍
                        </button>

                        <button
                            class="btn btn-sm btn-outline-danger ms-1"
                            onclick="vote('${song.id}', -1)"
                            type="button"
                        >
                            👎
                        </button>

                    </div>

                </div>

            `
        ).join("");
}


/* =========================================================
   VOTING
========================================================= */

async function vote(
    songID,
    value
) {

    try {

        const response =
            await fetch(
                `/api/songs/${songID}/vote`,
                {
                    method: "POST",

                    headers: {
                        "Content-Type":
                            "application/json"
                    },

                    body: JSON.stringify({

                        session_id:
                            session.session_id,

                        vote:
                            value
                    })
                }
            );

        if (!response.ok) {

            alert(
                await response.text()
            );

            return;
        }

        /*
         * Update immediately.
         */
        await loadParty();

    } catch (error) {

        console.error(
            "[Jukebox] vote failed:",
            error
        );
    }
}


/* =========================================================
   SEARCH
========================================================= */

$("searchButton")
    .addEventListener(
        "click",
        searchSongs
    );


$("searchInput")
    .addEventListener(
        "keydown",
        function (event) {

            if (
                event.key === "Enter"
            ) {

                searchSongs();
            }
        }
    );


async function searchSongs() {

    const query =
        $("searchInput")
            .value
            .trim();

    if (!query) {
        return;
    }

    const results =
        $("searchResults");

    results.innerHTML =
        `<div class="empty-state">
            Searching…
        </div>`;

    try {

        const response =
            await fetch(
                `/api/search/youtube?q=${encodeURIComponent(
                    query
                )}`
            );

        if (!response.ok) {

            throw new Error(
                await response.text()
            );
        }

        const data =
            await response.json();

        if (
            !data.results ||
            !data.results.length
        ) {

            results.innerHTML =
                `<div class="empty-state">
                    No results found
                </div>`;

            return;
        }

        results.innerHTML =
            data.results.map(
                song => `

                    <div class="search-result">

                        <img
                            class="search-thumb"
                            src="${escapeAttr(
                                song.thumbnail_url || ""
                            )}"
                            alt=""
                        >

                        <div
                            class="search-body"
                        >

                            <div
                                class="search-title"
                            >
                                ${escapeHTML(
                                    song.title
                                )}
                            </div>

                            <div
                                class="search-duration"
                            >
                                ${formatTime(
                                    song.duration_seconds
                                )}
                            </div>

                        </div>

                        <button
                            class="add-btn"
                            onclick='addSong(${JSON.stringify(
                                song
                            )})'
                        >
                            + Add
                        </button>

                    </div>
                `
            ).join("");

    } catch (error) {

        console.error(
            "[Jukebox] search failed:",
            error
        );

        results.innerHTML =
            `<div class="empty-state">
                Search failed
            </div>`;
    }
}


/* =========================================================
   ADD SONG
========================================================= */

async function addSong(song) {

    try {

        const response =
            await fetch(
                `/api/parties/${partyCode}/songs`,
                {
                    method: "POST",

                    headers: {
                        "Content-Type":
                            "application/json"
                    },

                    body: JSON.stringify({

                        video_id:
                            song.video_id,

                        title:
                            song.title,

                        thumbnail_url:
                            song.thumbnail_url,

                        duration_seconds:
                            Number(
                                song.duration_seconds ||
                                0
                            ),

                        session_id:
                            session.session_id
                    })
                }
            );

        if (!response.ok) {

            alert(
                await response.text()
            );

            return;
        }

        await loadParty();

    } catch (error) {

        console.error(
            "[Jukebox] add song failed:",
            error
        );
    }
}


/* =========================================================
   START
========================================================= */

loadParty();

/*
 * 1 second polling gives us party-wide synchronization
 * without depending on the browser WebSocket state.
 *
 * This also means:
 *
 * User A votes
 *     ↓
 * DB updated
 *     ↓
 * User B sees new vote within ~1 second
 *
 * User A pauses
 *     ↓
 * DB status = paused
 *     ↓
 * User B pauses automatically
 */
setInterval(
    loadParty,
    1000
);
