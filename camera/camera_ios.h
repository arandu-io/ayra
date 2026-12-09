// The iOS half of the live camera (camera_ios.m). Each call answers at once;
// the camera's work happens on its own queue, and what it has to say reaches Go
// through ayraCameraFrame and ayraCameraStatus.

void ayra_camera_start(int width, int height, int facing, int preview, int fps, int stabilization);
void ayra_camera_stop(void);

// ayra_camera_facing and ayra_camera_torch answer NULL when they did what was
// asked, or a code (static storage) saying why not: "not_running", "no_torch",
// "no_camera" or "torch_failed".
const char *ayra_camera_facing(int facing);
const char *ayra_camera_torch(int on);
