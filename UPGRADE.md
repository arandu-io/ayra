# Upgrade guide

What changed in a way that stops your code compiling, and what to write instead.

Additions are not listed. A new symbol breaks nothing.

## Unreleased -- a bearer token and the body of a refusal

Nothing stops compiling. A `client.StatusError` is now built with its `Body` and
`ContentType`, so a test that compared one with `==` or `reflect.DeepEqual`
against a value built by hand without them sees the difference; compare
`Status` instead, or `client.Status(err)`.

A server that issues tokens is reached with `client.WithBearer`, whose provider
is told which token the server refused so that it can renew:

```go
c, err := client.New(base, client.WithBearer(func(ctx context.Context, rejected string) (string, error) {
	return tokens.Current(ctx, rejected) // renews when rejected is the one in hand
}))
```

## Unreleased -- building with push notifications or live video

Nothing that compiled stops compiling. An application that imports `push` or
`live` needs more of `aru native:build` than before, and a project that
published its native target earlier needs nothing for the packages it does not
import.

For Android, push needs the libraries of the push service and the project's
configuration, neither of which is carried by `aru` or by this module:

```sh
aru native:build -target android/arm64 \
	-android-lib libs/ -google-services google-services.json
```

`libs/` holds the `.aar` and `.jar` files of `firebase-messaging` and of
everything it depends on, as one coherent set -- the AndroidX versions and not
the old support ones, and the Android variant of a library that ships both. Add
`google-services.json` to `.gitignore`: it holds the project's keys. The
application id has to be one of the packages the file lists, and `-appid` sets
it. The channel notifications are drawn in is named with
`-placeholder pushChannelId=alerts -placeholder pushChannelName=Alerts`.

For iOS, enable Push Notifications for the application identifier and download
the provisioning profile again; `aru` refuses to sign a push application with a
profile that lacks the `aps-environment` entitlement.

## Unreleased -- a request path is built from segments

`client.Client.Get` and `client.Client.Post` take a `client.Path` instead of a
string. A path is built with `client.At`, one argument per segment, and a query
with `Path.Query`:

```go
c.Get(ctx, "/")                                   // before
c.Get(ctx, client.At())                           // now

c.Post(ctx, "/login", form)                       // before
c.Post(ctx, client.At("login"), form)             // now

c.Get(ctx, "/teams/"+slug+"/members?page=2")      // before
c.Get(ctx, client.At("teams", slug, "members").
	Query(url.Values{"page": {"2"}}))             // now
```

A string spliced into a path was read as whatever its characters spelled: a
slug of `../admin/users/7?role=admin#` moved the request to another route and
added a field the server merges into its input. Each segment is now escaped on
its own, so a `/`, `?` or `#` inside one stays inside it, and the query arrives
only through `Path.Query`. A segment that is empty, `.` or `..` is refused with
`client.ErrSegment`, because escaping does not change those.

A path is always from the server's root, as an absolute string path was
before. The six files `aru` publishes for a native application use the new
form; a project published earlier has three calls to change, in `app.go`,
`home.go` and `sign_in.go`.
