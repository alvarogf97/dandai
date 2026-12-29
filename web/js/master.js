// master.js - Game Master UI logic for D&AI
document.addEventListener('DOMContentLoaded', function () {
    var btnNewGame = document.getElementById('btn-new-game');
    if (btnNewGame) {
        btnNewGame.addEventListener('click', async function () {
            var session = await apiPost('/api/sessions', {
                title: 'Nueva Aventura',
                preset_path: currentPreset,
            });
            currentSessionID = session.id;
            console.log('Created session:', currentSessionID);
        });
    }
});
