// Notifications every component on the page shares.
var guideNotifications = {
  unread: 3,
  add() {
    this.unread++;
  },
  markRead() {
    this.unread = 0;
  },
};
