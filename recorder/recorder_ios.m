@import AVFoundation;

#include <stdlib.h>
#include <string.h>

// The iOS half of package recorder: one AVAudioRecorder at a time, under one
// lock, since Go asks from any goroutine and the recorder's delegate answers
// on a thread of its own. AVAudioRecorder records off the main thread.

// The states, in the order of recorder.State.
enum { AYRA_IDLE = 0, AYRA_RECORDING = 1, AYRA_FINISHED = 2 };

@interface AyraRecorder : NSObject <AVAudioRecorderDelegate>
@property(nonatomic, strong) AVAudioRecorder *recorder;
@property(nonatomic) int state;
// stopping marks a stop asked by Go, so the delegate can tell it from the
// recorder stopping by itself at the longest duration.
@property(nonatomic) BOOL stopping;
@property(nonatomic) long long maxMS, finishedMS;
@end

static AyraRecorder *shared(void) {
	static AyraRecorder *r;
	static dispatch_once_t once;
	dispatch_once(&once, ^{
		r = [[AyraRecorder alloc] init];
	});
	return r;
}

@implementation AyraRecorder
// A recording that reached its longest duration stops by itself and keeps its
// file: it is Finished, and Stop hands it over as it would have.
- (void)audioRecorderDidFinishRecording:(AVAudioRecorder *)recorder successfully:(BOOL)flag {
	@synchronized(self) {
		if (recorder != self.recorder || self.stopping || self.state != AYRA_RECORDING) {
			return;
		}
		self.state = AYRA_FINISHED;
		self.finishedMS = self.maxMS;
	}
}
@end

// fileURL is where the recording is written: one file, replaced by every
// recording, in the application's temporary directory.
static NSURL *fileURL(void) {
	NSURL *dir = [[NSURL fileURLWithPath:NSTemporaryDirectory()] URLByAppendingPathComponent:@"ayra-recorder" isDirectory:YES];
	[[NSFileManager defaultManager] createDirectoryAtURL:dir withIntermediateDirectories:YES attributes:nil error:nil];
	return [dir URLByAppendingPathComponent:@"rec.m4a" isDirectory:NO];
}

static void deactivate(void) {
	[[AVAudioSession sharedInstance] setActive:NO withOptions:AVAudioSessionSetActiveOptionNotifyOthersOnDeactivation error:nil];
}

const char *ayra_recorder_start(long long maxMS) {
	AVAudioSession *session = [AVAudioSession sharedInstance];
	switch (session.recordPermission) {
	case AVAudioSessionRecordPermissionUndetermined:
		// The question goes on screen and the answer is the person's: this
		// press only asked, and the next one records.
		[session requestRecordPermission:^(BOOL granted) {}];
		return "asking";
	case AVAudioSessionRecordPermissionDenied:
		return "permission_denied";
	default:
		break;
	}
	AyraRecorder *r = shared();
	@synchronized(r) {
		if (r.recorder != nil) {
			return "busy";
		}
		NSError *error = nil;
		if (![session setCategory:AVAudioSessionCategoryPlayAndRecord mode:AVAudioSessionModeDefault
				options:AVAudioSessionCategoryOptionDefaultToSpeaker | AVAudioSessionCategoryOptionAllowBluetooth
				error:&error] ||
			![session setActive:YES error:&error]) {
			// Another application holding the audio session -- a call -- is
			// the usual reason.
			return "busy";
		}
		if (!session.isInputAvailable) {
			deactivate();
			return "no_microphone";
		}
		NSDictionary *settings = @{
			AVFormatIDKey : @(kAudioFormatMPEG4AAC),
			AVSampleRateKey : @44100.0,
			AVNumberOfChannelsKey : @1,
			AVEncoderBitRateKey : @64000,
			AVEncoderAudioQualityKey : @(AVAudioQualityHigh),
		};
		NSURL *url = fileURL();
		[[NSFileManager defaultManager] removeItemAtURL:url error:nil];
		AVAudioRecorder *recorder = [[AVAudioRecorder alloc] initWithURL:url settings:settings error:&error];
		if (recorder == nil) {
			deactivate();
			return "recorder_failed";
		}
		recorder.delegate = r;
		recorder.meteringEnabled = YES;
		if (![recorder prepareToRecord] || ![recorder recordForDuration:maxMS / 1000.0]) {
			deactivate();
			return "busy";
		}
		r.recorder = recorder;
		r.state = AYRA_RECORDING;
		r.stopping = NO;
		r.maxMS = maxMS;
		r.finishedMS = 0;
	}
	return NULL;
}

const char *ayra_recorder_stop(void **data, int *n, long long *ms) {
	*data = NULL;
	*n = 0;
	*ms = 0;
	AyraRecorder *r = shared();
	NSURL *url = nil;
	@synchronized(r) {
		if (r.recorder == nil) {
			return "not_recording";
		}
		if (r.state == AYRA_RECORDING) {
			*ms = (long long)(r.recorder.currentTime * 1000);
			r.stopping = YES;
			[r.recorder stop];
		} else {
			*ms = r.finishedMS;
		}
		url = r.recorder.url;
		r.recorder = nil;
		r.state = AYRA_IDLE;
	}
	deactivate();
	NSData *bytes = [NSData dataWithContentsOfURL:url];
	[[NSFileManager defaultManager] removeItemAtURL:url error:nil];
	if (bytes.length == 0) {
		return "empty_recording";
	}
	void *copy = malloc(bytes.length);
	if (copy == NULL) {
		return "out_of_memory";
	}
	memcpy(copy, bytes.bytes, bytes.length);
	*data = copy;
	*n = (int)bytes.length;
	return NULL;
}

void ayra_recorder_cancel(void) {
	AyraRecorder *r = shared();
	@synchronized(r) {
		if (r.recorder == nil) {
			return;
		}
		r.stopping = YES;
		[r.recorder stop];
		[r.recorder deleteRecording];
		r.recorder = nil;
		r.state = AYRA_IDLE;
	}
	deactivate();
}

void ayra_recorder_status(int *state, long long *elapsedMS, long long *milliDB) {
	AyraRecorder *r = shared();
	@synchronized(r) {
		*state = r.recorder != nil ? r.state : AYRA_IDLE;
		*elapsedMS = 0;
		*milliDB = -160000;
		if (r.recorder == nil) {
			return;
		}
		if (r.state == AYRA_FINISHED) {
			*elapsedMS = r.finishedMS;
			return;
		}
		*elapsedMS = (long long)(r.recorder.currentTime * 1000);
		[r.recorder updateMeters];
		*milliDB = (long long)([r.recorder averagePowerForChannel:0] * 1000);
	}
}
