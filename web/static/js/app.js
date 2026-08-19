const createButton =
    document.getElementById("createPartyBtn");

const joinButton =
    document.getElementById("joinPartyBtn");

const partyCodeInput =
    document.getElementById("partyCode");

const userNameInput =
    document.getElementById("userName");

const errorElement =
    document.getElementById("error");

function showError(message) {
    errorElement.textContent = message;
    errorElement.classList.remove("d-none");
}

function saveSession(data) {
    localStorage.setItem(
        "jukebox_session",
        JSON.stringify(data)
    );
}

createButton.addEventListener(
    "click",
    async () => {

        const name =
            userNameInput.value.trim();

        if (!name) {
            showError("Please enter your name.");
            userNameInput.focus();
            return;
        }

        try {

            createButton.disabled = true;

            const response = await fetch(
                "/api/parties",
                {
                    method: "POST",
                    headers: {
                        "Content-Type":
                            "application/json"
                    },
                    body: JSON.stringify({
                        name: name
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

            saveSession(data);

            window.location.href =
                `/player.html?code=${data.party_code}`;

        } catch (error) {

            showError(error.message);

            createButton.disabled = false;
        }
    }
);


joinButton.addEventListener(
    "click",
    async () => {

        const partyCode =
            partyCodeInput.value
                .trim()
                .toUpperCase();

        const name =
            userNameInput.value.trim();

        if (!name) {
            showError("Please enter your name.");
            userNameInput.focus();
            return;
        }

        if (!partyCode) {
            showError(
                "Please enter a party code."
            );
            partyCodeInput.focus();
            return;
        }

        try {

            joinButton.disabled = true;

            const response = await fetch(
                "/api/parties/join",
                {
                    method: "POST",
                    headers: {
                        "Content-Type":
                            "application/json"
                    },
                    body: JSON.stringify({
                        party_code: partyCode,
                        name: name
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

            saveSession(data);

            window.location.href =
                `/player.html?code=${data.party_code}`;

        } catch (error) {

            showError(error.message);

            joinButton.disabled = false;
        }
    }
);

