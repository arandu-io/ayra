# Release Notes

## Unreleased

### Added

- `push`: push notifications on the device. `Request` asks for the permission
  and starts the registration, `Token` and `Tokens` answer the token,
  `Messages` delivers what arrives while the application is in front and
  `Opened` the notification a person touched, with its link. The channels hold
  what arrived before anybody read, so the notification that started the
  application is not lost. Android is Firebase Cloud Messaging; iOS is the APNs
  token, and `Kind` says which.
- `live`: the live video a camera's node serves over a WebSocket. `Stream`
  reads the node's format, joins a picture sent in pieces, renews the session
  when the node ends it with code 4001, and tells busy, full and lost apart.
  `Player` adds a hardware decoder and the frame to draw, and closes the socket
  when nothing has drawn the picture for five seconds. MediaCodec on Android,
  VideoToolbox on iOS and macOS; the other targets have no decoder.
- `widget.LiveProps` and `widget.Live`: a live video drawn uncropped, with a
  caption over a dimmed picture and an overlay hook that is given the picture's
  rectangle and the camera's own pixel size.
- `engine/app/permission/notifications`: the permission package for
  notifications.
- The Android activity tells native capabilities about the intents it receives
  and the permission results, which is how a notification that was touched
  reaches `push`.

- `client`: a refusal keeps the start of its body. `StatusError` gains `Body`
  (at most `ErrorBodyLimit`, 64 KiB), `ContentType` and `Into`, which decodes
  the server's error envelope, so a screen can act on the code the server gave
  with a 401 or a 403 and not only on the number.
- `client.WithBearer` sends `Authorization: Bearer` on every request, for a
  server that issues tokens. The provider is called under a lock, so concurrent
  requests wait for one renewal, and a request refused with 401 is repeated
  once after the provider is told which token was refused. The token is sent
  only to the server the client was made for.
- `client.Client.Download` fetches bytes -- an image, a document -- under the
  same credential and the same refusal to leave the server, with its own limit
  (`DefaultDownloadLimit`, `WithDownloadLimit`).

### Security

- `client`: a request never leaves the server the client was made for. A
  redirect to another host, port or scheme -- including https to http -- is
  refused before it is sent, so the CSRF token and a re-sent form body no longer
  reach it, and an answer that arrived from anywhere else is not read and its
  token is not remembered. The refusal wraps the new `client.ErrOffServer`.
- `client`: a request path is built from segments, each escaped on its own, so a
  value placed in a path can no longer move the request to another route or add
  query fields. `Get` and `Post` take a `client.Path` built with `client.At`;
  see UPGRADE.md.
- `widget`: a control drawn disabled -- by its own flag or inside a disabled
  context -- no longer reports a press or a key, and a checkbox, radio or switch
  drawn disabled no longer changes its value. The clickable beneath every
  control registers no target while it is disabled.
- `engine/widget`: a masked editor -- the password kind of `widget.Input` --
  ignores copy and cut, and the snippet it hands the platform input method (the
  hidden text area in the browser, the keyboard application on a phone) carries
  the mask rather than the text.
- `client`: an answer is refused with the new `*client.TooLargeError` once it
  holds more than `client.DefaultPageLimit` (8 MiB) after decompression, so a
  small compressed body can no longer inflate into hundreds of megabytes.
  `client.WithPageLimit` sets a different limit.
- `widget`: a pager and a carousel hold a button only for each page or position
  they show, and compute the row from the window, so a total sent by the server
  no longer costs an allocation of that size on every frame.
- `client`: a session cookie limited by `Max-Age` is kept with the expiry that
  age means, in the file store and in memory, so it ends when the server said it
  would instead of living on disk with no end; an age below zero deletes it.
- `widget`: a select whose choice is past the end of its options answers no
  choice, as it draws; a file picker does not draw, and so never reports, an
  entry whose name is empty, `.`, `..` or holds a separator or a NUL.
- `engine/widget`: a read-only editor refuses text that arrives as data -- a
  paste answered after it became read-only, or text dropped onto it.

## [v0.2.0](https://github.com/arandu-io/ayra/compare/module/v0.1.2...v0.2.0) - 2026-10-25

**Full Changelog**: https://github.com/arandu-io/ayra/compare/module/v0.1.2...v0.2.0

## v0.1.0 - 2026-09-14

First release.
