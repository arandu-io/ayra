@import AVFoundation;
@import PhotosUI;
@import QuickLook;
@import UIKit;
@import UniformTypeIdentifiers;

#include "_cgo_export.h"
#include "media_ios.h"

// The iOS half of package media. Every controller is presented and dismissed
// on the main queue; the work that takes time -- decoding a photograph,
// reading a document -- runs on a global queue, and the answer reaches Go
// through ayraMediaPicked from there. One request is open at a time (the Go
// half refuses a second), so one strong reference keeps its delegate alive
// until it has answered.

// The pickers, in the order of media.go's kindGallery, kindCamera and
// kindDocument.
enum { AYRA_GALLERY = 0, AYRA_CAMERA = 1, AYRA_DOCUMENT = 2 };

// answer hands Go the request's outcome: a file, or a code and its detail.
static void answer(int requestID, NSData *data, NSString *name, NSString *type, const char *code, NSString *detail) {
	ayraMediaPicked(requestID, data != nil ? (void *)data.bytes : NULL, data != nil ? (int)data.length : 0,
			(char *)(name != nil ? name.UTF8String : ""), (char *)(type != nil ? type.UTF8String : ""),
			(char *)(code != NULL ? code : ""), (char *)(detail != nil ? detail.UTF8String : ""));
}

// topController is the view controller everything is presented over: the key
// window's root, followed up through what it already presents, since UIKit
// presents from one controller at a time. Main thread.
static UIViewController *topController(void) {
	UIWindow *key = nil;
	for (UIScene *scene in [UIApplication sharedApplication].connectedScenes) {
		if (![scene isKindOfClass:[UIWindowScene class]]) {
			continue;
		}
		for (UIWindow *w in ((UIWindowScene *)scene).windows) {
			if (w.isKeyWindow) {
				key = w;
			}
		}
	}
	if (key == nil) {
		key = [UIApplication sharedApplication].windows.firstObject;
	}
	UIViewController *top = key.rootViewController;
	while (top.presentedViewController != nil && !top.presentedViewController.isBeingDismissed) {
		top = top.presentedViewController;
	}
	return top;
}

// fitted is the picture upright, its longer side no longer than maxSide, as a
// JPEG of the quality asked. UIImage.size already counts the orientation the
// camera wrote, and drawing it into a renderer applies it, so the bytes stand
// as the person saw the picture and carry no orientation of their own.
static NSData *fitted(UIImage *image, int maxSide, int quality) {
	CGSize size = CGSizeMake(image.size.width * image.scale, image.size.height * image.scale);
	CGFloat longer = MAX(size.width, size.height);
	if (longer <= 0) {
		return nil;
	}
	CGFloat scale = MIN(1.0, (CGFloat)maxSide / longer);
	CGSize target = CGSizeMake(MAX(1, floor(size.width * scale)), MAX(1, floor(size.height * scale)));
	UIGraphicsImageRendererFormat *format = [UIGraphicsImageRendererFormat preferredFormat];
	format.scale = 1;
	format.opaque = YES;
	UIGraphicsImageRenderer *renderer = [[UIGraphicsImageRenderer alloc] initWithSize:target format:format];
	UIImage *drawn = [renderer imageWithActions:^(UIGraphicsImageRendererContext *ctx) {
		[[UIColor whiteColor] setFill];
		UIRectFill(CGRectMake(0, 0, target.width, target.height));
		[image drawInRect:CGRectMake(0, 0, target.width, target.height)];
	}];
	return UIImageJPEGRepresentation(drawn, MIN(MAX(quality, 1), 100) / 100.0);
}

// contentTypes are the types the document picker offers for the media types
// asked: "image/*" and the like as their families, the rest by UTType's own
// table, and every file when nothing asked is known.
static NSArray<UTType *> *contentTypes(NSString *joined) {
	NSMutableArray<UTType *> *types = [NSMutableArray array];
	for (NSString *raw in [joined componentsSeparatedByString:@","]) {
		NSString *mime = [raw stringByTrimmingCharactersInSet:[NSCharacterSet whitespaceCharacterSet]];
		UTType *t = nil;
		if (mime.length == 0) {
			continue;
		} else if ([mime isEqualToString:@"*/*"]) {
			t = UTTypeItem;
		} else if ([mime isEqualToString:@"image/*"]) {
			t = UTTypeImage;
		} else if ([mime isEqualToString:@"audio/*"]) {
			t = UTTypeAudio;
		} else if ([mime isEqualToString:@"video/*"]) {
			t = UTTypeMovie;
		} else if ([mime isEqualToString:@"text/*"]) {
			t = UTTypeText;
		} else {
			t = [UTType typeWithMIMEType:mime];
		}
		if (t != nil) {
			[types addObject:t];
		}
	}
	if (types.count == 0) {
		[types addObject:UTTypeItem];
	}
	return types;
}

@interface AyraMediaRequest : NSObject <PHPickerViewControllerDelegate, UIImagePickerControllerDelegate,
		UINavigationControllerDelegate, UIDocumentPickerDelegate, UIAdaptivePresentationControllerDelegate>
@property(nonatomic) int requestID;
@property(nonatomic) int maxSide, quality;
@property(nonatomic) long long maxBytes;
@property(nonatomic) BOOL answered;
@end

// current is the request that is open: the controllers hold their delegates
// weakly, and this holds it until it has answered.
static AyraMediaRequest *current;

@implementation AyraMediaRequest

// finish answers once and lets the request go. Any thread.
- (void)finish:(NSData *)data name:(NSString *)name type:(NSString *)type code:(const char *)code detail:(NSString *)detail {
	@synchronized(self) {
		if (self.answered) {
			return;
		}
		self.answered = YES;
	}
	answer(self.requestID, data, name, type, code, detail);
	dispatch_async(dispatch_get_main_queue(), ^{
		if (current == self) {
			current = nil;
		}
	});
}

- (void)cancel {
	[self finish:nil name:nil type:nil code:"canceled" detail:nil];
}

// image is a picture the person chose or took, fitted off the main thread.
- (void)image:(UIImage *)image {
	if (image == nil) {
		[self finish:nil name:nil type:nil code:"unreadable" detail:@"the picture could not be decoded"];
		return;
	}
	dispatch_async(dispatch_get_global_queue(QOS_CLASS_USER_INITIATED, 0), ^{
		NSData *jpeg = fitted(image, self.maxSide, self.quality);
		if (jpeg.length == 0) {
			[self finish:nil name:nil type:nil code:"unreadable" detail:@"the picture could not be written as a JPEG"];
			return;
		}
		[self finish:jpeg name:@"foto.jpg" type:@"image/jpeg" code:NULL detail:nil];
	});
}

// A picker pulled down with a swipe says nothing to its own delegate.
- (void)presentationControllerDidDismiss:(UIPresentationController *)presentationController {
	[self cancel];
}

// ---- gallery -----------------------------------------------------------

- (void)picker:(PHPickerViewController *)picker didFinishPicking:(NSArray<PHPickerResult *> *)results {
	[picker dismissViewControllerAnimated:YES completion:nil];
	NSItemProvider *provider = results.firstObject.itemProvider;
	if (provider == nil) {
		[self cancel];
		return;
	}
	if (![provider canLoadObjectOfClass:[UIImage class]]) {
		[self finish:nil name:nil type:nil code:"unreadable" detail:@"the item is not a picture"];
		return;
	}
	[provider loadObjectOfClass:[UIImage class] completionHandler:^(id<NSItemProviderReading> object, NSError *error) {
		if (error != nil || ![(NSObject *)object isKindOfClass:[UIImage class]]) {
			[self finish:nil name:nil type:nil code:"unreadable" detail:error.localizedDescription];
			return;
		}
		[self image:(UIImage *)object];
	}];
}

// ---- camera ------------------------------------------------------------

- (void)imagePickerController:(UIImagePickerController *)picker didFinishPickingMediaWithInfo:(NSDictionary<UIImagePickerControllerInfoKey, id> *)info {
	[picker dismissViewControllerAnimated:YES completion:nil];
	[self image:info[UIImagePickerControllerOriginalImage]];
}

- (void)imagePickerControllerDidCancel:(UIImagePickerController *)picker {
	[picker dismissViewControllerAnimated:YES completion:nil];
	[self cancel];
}

// ---- documents ---------------------------------------------------------

- (void)documentPicker:(UIDocumentPickerViewController *)controller didPickDocumentsAtURLs:(NSArray<NSURL *> *)urls {
	NSURL *url = urls.firstObject;
	if (url == nil) {
		[self cancel];
		return;
	}
	dispatch_async(dispatch_get_global_queue(QOS_CLASS_USER_INITIATED, 0), ^{
		[self document:url];
	});
}

- (void)documentPickerWasCancelled:(UIDocumentPickerViewController *)controller {
	[self cancel];
}

// document reads the copy the picker made, refusing it by its size before
// the bytes are read, and deletes it: the copy is the application's, in its
// own inbox, and nothing else will clear it.
- (void)document:(NSURL *)url {
	BOOL scoped = [url startAccessingSecurityScopedResource];
	NSNumber *size = nil;
	UTType *type = nil;
	[url getResourceValue:&size forKey:NSURLFileSizeKey error:nil];
	[url getResourceValue:&type forKey:NSURLContentTypeKey error:nil];
	if (type == nil && url.pathExtension.length > 0) {
		type = [UTType typeWithFilenameExtension:url.pathExtension];
	}
	NSString *mime = type.preferredMIMEType ?: @"application/octet-stream";
	NSString *name = url.lastPathComponent;
	if (self.maxBytes > 0 && size != nil && size.longLongValue > self.maxBytes) {
		if (scoped) {
			[url stopAccessingSecurityScopedResource];
		}
		[[NSFileManager defaultManager] removeItemAtURL:url error:nil];
		[self finish:nil name:nil type:nil code:"too_large" detail:nil];
		return;
	}
	NSError *error = nil;
	NSData *data = [NSData dataWithContentsOfURL:url options:NSDataReadingMappedIfSafe error:&error];
	if (scoped) {
		[url stopAccessingSecurityScopedResource];
	}
	if (data == nil) {
		[self finish:nil name:nil type:nil code:"unreadable" detail:error.localizedDescription];
		return;
	}
	if (self.maxBytes > 0 && (long long)data.length > self.maxBytes) {
		[[NSFileManager defaultManager] removeItemAtURL:url error:nil];
		[self finish:nil name:nil type:nil code:"too_large" detail:nil];
		return;
	}
	// The mapping goes with the file: the bytes are copied before it is
	// deleted.
	data = [NSData dataWithData:data];
	[[NSFileManager defaultManager] removeItemAtURL:url error:nil];
	[self finish:data name:name type:mime code:NULL detail:nil];
}

@end

void ayra_media_pick(int requestID, int kind, const char *types, int maxSide, int quality, long long maxBytes) {
	NSString *joined = [NSString stringWithUTF8String:types != NULL ? types : ""];
	dispatch_async(dispatch_get_main_queue(), ^{
		AyraMediaRequest *req = [[AyraMediaRequest alloc] init];
		req.requestID = requestID;
		req.maxSide = maxSide;
		req.quality = quality;
		req.maxBytes = maxBytes;
		UIViewController *top = topController();
		if (top == nil) {
			[req finish:nil name:nil type:nil code:"no_window" detail:nil];
			return;
		}
		UIViewController *shown = nil;
		switch (kind) {
		case AYRA_GALLERY: {
			PHPickerConfiguration *config = [[PHPickerConfiguration alloc] init];
			config.filter = [PHPickerFilter imagesFilter];
			config.selectionLimit = 1;
			PHPickerViewController *picker = [[PHPickerViewController alloc] initWithConfiguration:config];
			picker.delegate = req;
			shown = picker;
			break;
		}
		case AYRA_CAMERA: {
			if (![UIImagePickerController isSourceTypeAvailable:UIImagePickerControllerSourceTypeCamera]) {
				[req finish:nil name:nil type:nil code:"no_app" detail:nil];
				return;
			}
			AVAuthorizationStatus status = [AVCaptureDevice authorizationStatusForMediaType:AVMediaTypeVideo];
			if (status == AVAuthorizationStatusDenied || status == AVAuthorizationStatusRestricted) {
				[req finish:nil name:nil type:nil code:"permission_denied" detail:nil];
				return;
			}
			UIImagePickerController *picker = [[UIImagePickerController alloc] init];
			picker.sourceType = UIImagePickerControllerSourceTypeCamera;
			picker.mediaTypes = @[ UTTypeImage.identifier ];
			picker.delegate = req;
			shown = picker;
			break;
		}
		case AYRA_DOCUMENT: {
			UIDocumentPickerViewController *picker =
				[[UIDocumentPickerViewController alloc] initForOpeningContentTypes:contentTypes(joined) asCopy:YES];
			picker.allowsMultipleSelection = NO;
			picker.delegate = req;
			shown = picker;
			break;
		}
		default:
			[req finish:nil name:nil type:nil code:"unknown_picker" detail:nil];
			return;
		}
		current = req;
		shown.presentationController.delegate = req;
		[top presentViewController:shown animated:YES completion:nil];
	});
}

// ---- viewer ----------------------------------------------------------------

@interface AyraMediaPreview : NSObject <QLPreviewControllerDataSource, QLPreviewControllerDelegate>
@property(nonatomic, strong) NSURL *url;
@end

// preview keeps the data source of the document shown, which the controller
// holds weakly, until it is dismissed.
static AyraMediaPreview *preview;

@implementation AyraMediaPreview
- (NSInteger)numberOfPreviewItemsInPreviewController:(QLPreviewController *)controller {
	return 1;
}

- (id<QLPreviewItem>)previewController:(QLPreviewController *)controller previewItemAtIndex:(NSInteger)index {
	return self.url;
}

- (void)previewControllerDidDismiss:(QLPreviewController *)controller {
	[[NSFileManager defaultManager] removeItemAtURL:self.url error:nil];
	if (preview == self) {
		preview = nil;
	}
}
@end

const char *ayra_media_open(const void *data, int n, const char *name) {
	NSURL *dir = [[NSURL fileURLWithPath:NSTemporaryDirectory()] URLByAppendingPathComponent:@"ayra-media/open" isDirectory:YES];
	if (![[NSFileManager defaultManager] createDirectoryAtURL:dir withIntermediateDirectories:YES attributes:nil error:nil]) {
		return "unreadable";
	}
	// The Go half made the name safe: no folder, nothing a file system
	// refuses.
	NSURL *url = [dir URLByAppendingPathComponent:[NSString stringWithUTF8String:name] isDirectory:NO];
	NSData *bytes = [NSData dataWithBytes:data length:(NSUInteger)n];
	if (![bytes writeToURL:url options:NSDataWritingAtomic | NSDataWritingFileProtectionComplete error:nil]) {
		return "unreadable";
	}
	if (![QLPreviewController canPreviewItem:url]) {
		[[NSFileManager defaultManager] removeItemAtURL:url error:nil];
		return "no_app";
	}
	dispatch_async(dispatch_get_main_queue(), ^{
		UIViewController *top = topController();
		if (top == nil) {
			return;
		}
		AyraMediaPreview *source = [[AyraMediaPreview alloc] init];
		source.url = url;
		preview = source;
		QLPreviewController *controller = [[QLPreviewController alloc] init];
		controller.dataSource = source;
		controller.delegate = source;
		[top presentViewController:controller animated:YES completion:nil];
	});
	return NULL;
}

// ---- player ----------------------------------------------------------------

@interface AyraMediaPlayer : NSObject <AVAudioPlayerDelegate>
@property(nonatomic, strong) AVAudioPlayer *player;
@end

// The one player, touched by Go's goroutines and by the delegate on the main
// thread, always under its own lock.
static AyraMediaPlayer *sharedPlayer(void) {
	static AyraMediaPlayer *p;
	static dispatch_once_t once;
	dispatch_once(&once, ^{
		p = [[AyraMediaPlayer alloc] init];
	});
	return p;
}

@implementation AyraMediaPlayer
// A sound that came to its end goes back to its start, as a messenger's
// voice message does, ready to be played again.
- (void)audioPlayerDidFinishPlaying:(AVAudioPlayer *)player successfully:(BOOL)flag {
	@synchronized(self) {
		if (player == self.player) {
			player.currentTime = 0;
		}
	}
}
@end

// fileTypeHint is the container AVAudioPlayer is told the bytes are in, for
// the types a voice message comes in; nil lets it look.
static NSString *fileTypeHint(NSString *type) {
	if ([type hasPrefix:@"audio/mp4"] || [type hasPrefix:@"audio/m4a"] || [type hasPrefix:@"audio/x-m4a"]) {
		return AVFileTypeAppleM4A;
	}
	if ([type hasPrefix:@"audio/mpeg"] || [type hasPrefix:@"audio/mp3"]) {
		return AVFileTypeMPEGLayer3;
	}
	if ([type hasPrefix:@"audio/aac"]) {
		return @"public.aac-audio";
	}
	return nil;
}

const char *ayra_media_player_load(const void *data, int n, const char *type) {
	NSData *bytes = [NSData dataWithBytes:data length:(NSUInteger)n];
	NSString *hint = fileTypeHint([NSString stringWithUTF8String:type != NULL ? type : ""]);
	AVAudioSession *session = [AVAudioSession sharedInstance];
	if (![session setCategory:AVAudioSessionCategoryPlayback mode:AVAudioSessionModeSpokenAudio options:0 error:nil] ||
		![session setActive:YES error:nil]) {
		return "audio_session";
	}
	AyraMediaPlayer *p = sharedPlayer();
	@synchronized(p) {
		[p.player stop];
		p.player = nil;
		NSError *error = nil;
		AVAudioPlayer *player = [[AVAudioPlayer alloc] initWithData:bytes fileTypeHint:hint error:&error];
		if (player == nil) {
			// WebM and Ogg (a voice message recorded in a browser) are not
			// containers AVAudioPlayer reads.
			return "unplayable";
		}
		player.delegate = p;
		[player prepareToPlay];
		p.player = player;
	}
	return NULL;
}

const char *ayra_media_player_start(void) {
	AyraMediaPlayer *p = sharedPlayer();
	@synchronized(p) {
		if (p.player == nil) {
			return "not_loaded";
		}
		if (!p.player.playing && ![p.player play]) {
			return "unplayable";
		}
	}
	return NULL;
}

void ayra_media_player_pause(void) {
	AyraMediaPlayer *p = sharedPlayer();
	@synchronized(p) {
		[p.player pause];
	}
}

void ayra_media_player_seek(long long ms) {
	AyraMediaPlayer *p = sharedPlayer();
	@synchronized(p) {
		if (p.player != nil) {
			p.player.currentTime = MIN(MAX(ms / 1000.0, 0), p.player.duration);
		}
	}
}

void ayra_media_player_release(void) {
	AyraMediaPlayer *p = sharedPlayer();
	@synchronized(p) {
		[p.player stop];
		p.player = nil;
	}
	[[AVAudioSession sharedInstance] setActive:NO withOptions:AVAudioSessionSetActiveOptionNotifyOthersOnDeactivation error:nil];
}

void ayra_media_player_state(int *playing, long long *position, long long *duration) {
	AyraMediaPlayer *p = sharedPlayer();
	@synchronized(p) {
		*playing = p.player.playing ? 1 : 0;
		*position = (long long)(p.player.currentTime * 1000);
		*duration = (long long)(p.player.duration * 1000);
	}
}
