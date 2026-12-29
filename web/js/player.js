// player.js - Player UI logic for D&AI
document.addEventListener('DOMContentLoaded', function () {
    var btnJoin = document.getElementById('btn-join');
    if (btnJoin) {
        btnJoin.addEventListener('click', async function () {
            var name = document.getElementById('player-name').value;
            if (!name) return alert('Ingresa tu nombre');
            console.log('Joining as:', name);
            // Connect to session and start game panel
            document.getElementById('setup-panel').style.display = 'none';
            document.getElementById('game-panel').style.display = 'block';
        });
    }

    var actionForm = document.getElementById('action-form');
    if (actionForm) {
        actionForm.addEventListener('submit', function (e) {
            e.preventDefault();
            var input = document.getElementById('action-input');
            if (input.value.trim()) {
                console.log('Action sent:', input.value);
                input.value = '';
            }
        });
    }
});
