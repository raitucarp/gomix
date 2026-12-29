// An inbox that adds notifications and marks them read.
function guideInbox() {
  return {
    get empty() {
      return Alpine.store("guideNotifications").unread === 0;
    },
    receive() {
      Alpine.store("guideNotifications").add();
    },
    markRead() {
      Alpine.store("guideNotifications").markRead();
    },
  };
}
