# Variables and restarts

## Two ways to apply a change

| | What happens | When to choose it |
| --- | --- | --- |
| **Live** (« À chaud ») | The value arrives while the application runs, without any interruption | The application reads it again while it runs: see [Live changes](live.md) |
| **At the restart** (« Au redémarrage ») | The launcher restarts the process, not the container | Everything else. This is the safe choice |

## Choose the time

A change that needs a restart asks when: now, today at 22:00, or a precise date. Changes that wait leave together, so there is a single interruption. Until then, the current values stay active.

The launcher receives the values and the time in advance. The restart happens on time even if the vault is down at that moment.

## Global, or for one application

![The variables of a project: some are global, others belong to one application](../../images/niveaux-light.png)

A **global** variable (« Globale ») goes to every application of the environment. A variable can also **belong to one application**: the others learn neither its value nor its name.

- **The same name at both levels**: the application receives its own, and the table says so.
- **Its own restart**: changing a variable of one application restarts that one only, at a time of its own.
- **Moving a variable**: the menu of a line offers « Rendre globale » or « Réserver à une application ». The application that already had the value does not restart.
- **Before making a secret global**, think of every application that will receive it. After « Réserver », those that had it may still remember it: change the value.
- **« Retirer »** an application erases its own variables too.

## What the states mean

| State | Meaning |
| --- | --- |
| « Enregistrée » (saved) | No application receives it yet |
| « En cours » (in progress) | Sent, waiting for an answer |
| « En attente » (waiting) | Planned for the next restart, at the time shown |
| « Transmise » (sent) | Delivered live, but the application did not say that it read it |
| « Appliquée » (applied) | Every application concerned started with it, or confirmed that it read it |
| « Refusée » (refused) | An application refused it or did not come back. The previous value is active again |

## When a value is wrong

A bad value undoes itself when:

- the application refuses it, [live](live.md#refuse-a-value);
- the application stops within 10 seconds of the restart;
- `BRAISE_HEALTH_URL` is set and does not answer within a minute.

If this happens within ten minutes, a global variable goes back to its previous value for all the applications. Later, only the application that refused keeps the old value: the others are not restarted without warning.

## Copy the values elsewhere

The export gives either the globals, or everything one application receives, in a `.env` file. It asks for a fresh code, because the values are readable in it.
