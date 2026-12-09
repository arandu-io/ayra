// The iOS half of package media (media_ios.m).
//
// ayra_media_pick answers at once: the picker is presented on the main queue,
// and what the person chose -- or why there is nothing -- reaches Go later
// through ayraMediaPicked, with the id it was asked under. types are the media
// types the document picker offers, joined by commas; empty offers every file.
void ayra_media_pick(int id, int kind, const char *types, int maxSide, int quality, long long maxBytes);

// The calls below answer NULL when they did what was asked, or a code (static
// storage) saying why not, which media.errorOf turns into an error.

// ayra_media_open copies the file before it returns, writes it to the
// application's temporary directory under its name and shows it in a
// QLPreviewController over the window.
const char *ayra_media_open(const void *data, int n, const char *name);

// The player keeps one AVAudioPlayer. ayra_media_player_load copies the bytes
// before it returns.
const char *ayra_media_player_load(const void *data, int n, const char *type);
const char *ayra_media_player_start(void);
void ayra_media_player_pause(void);
void ayra_media_player_seek(long long ms);
void ayra_media_player_release(void);
void ayra_media_player_state(int *playing, long long *position, long long *duration);
