import Alpine from 'alpine';
import 'htmx';

function kanban() {
  return {
    cards: {},
    dragged: null,
    fields: {
      repo: null,
    },
    init(el) {
      const fields = JSON.parse(el.dataset.fields);
      Object.assign(this, {
        fields: { ...this.fields, ...fields },
      });

      document.querySelectorAll(".card").forEach(card => {
        const id = card.dataset.id;
        const column = card.dataset.column;
        this.cards[id] = {id, column, el: card};
      })
    },
    drag(cardEl) {
      this.dragged = cardEl.dataset.id;
    },
    drop(columnEl) {
      if (!this.dragged) return;

      const column = columnEl.dataset.column;
      const card = this.cards[this.dragged];

      // move
      columnEl.appendChild(card.el);
      card.column = column;

      // sync to server
      this.sync(card);
    },
    sync(card) {
      fetch(`/api/repo/${this.fields.repo}/issue/${card.id}/move`, {
        method: "POST",
        headers: {"content-type": "application/json"},
        body: JSON.stringify({
          column: card.column,
        })
      })
    }
  }
}

// register alpine data
Alpine.data('kanban', kanban);
Alpine.start();

