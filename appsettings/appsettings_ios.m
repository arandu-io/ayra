@import UIKit;

void ayra_appsettings_open(void) {
	dispatch_async(dispatch_get_main_queue(), ^{
		NSURL *url = [NSURL URLWithString:UIApplicationOpenSettingsURLString];
		if (url != nil) {
			[[UIApplication sharedApplication] openURL:url options:@{} completionHandler:nil];
		}
	});
}
