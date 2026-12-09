@import UIKit;

void ayra_haptic_play(int effect) {
	dispatch_async(dispatch_get_main_queue(), ^{
		switch (effect) {
		case 1: {
			UINotificationFeedbackGenerator *g = [[UINotificationFeedbackGenerator alloc] init];
			[g notificationOccurred:UINotificationFeedbackTypeSuccess];
			break;
		}
		case 2: {
			UINotificationFeedbackGenerator *g = [[UINotificationFeedbackGenerator alloc] init];
			[g notificationOccurred:UINotificationFeedbackTypeError];
			break;
		}
		default: {
			UIImpactFeedbackGenerator *g = [[UIImpactFeedbackGenerator alloc] initWithStyle:UIImpactFeedbackStyleLight];
			[g impactOccurred];
			break;
		}
		}
	});
}
