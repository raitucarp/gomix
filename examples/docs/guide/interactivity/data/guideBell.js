// A bell that shows how many notifications are unread.
function guideBell() {
  return {
    get unread() {
      return Alpine.store("guideNotifications").unread;
    },
    get label() {
      return this.unread === 0 ? "No new notifications" : this.unread + " new";
    },
  };
}
