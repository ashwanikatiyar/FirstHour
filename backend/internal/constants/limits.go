package constants

// SessionMailboxLimit is how many messages may wait for one call. A call reads
// its mailbox constantly, so reaching this means something is badly wrong.
const SessionMailboxLimit = 256
