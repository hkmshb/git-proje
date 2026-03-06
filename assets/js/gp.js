import Alpine from 'alpine';

function kanban() {
  return {
    cards: {},
    dragged: null,
    drag(elCard) {
      this.dragged = elCard.dataset.id;
    },
    drop(elCol) {
      if (!this.dragged) return;

      const column = elCol.dataset.column;
      const card = this.cards[this.dragged];

      // move
      elCol.appendChild(card.el);
      card.column = column;

      // TODO: sync to server
    },
    init() {
      document.querySelectorAll(".card").forEach(card => {
        const id = card.dataset.id;
        const column = card.dataset.column;
        this.cards[id] = {id, column, el: card};
      })
    }
  }
}

// register alpine data
Alpine.data('kanban', kanban);
Alpine.start();

