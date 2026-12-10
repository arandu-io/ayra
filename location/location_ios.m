@import CoreLocation;
@import Foundation;

#include <stdlib.h>
#include <string.h>

// The iOS half of package location: one CLLocationManager, made and driven on
// the main queue as CoreLocation asks, its newest position and its flags kept
// under a lock for Go to read from any goroutine. Go never waits for the main
// queue: the frame may be drawing there, calling Go, and waiting would hang
// both. The authorization is read through the class methods, which answer on
// any thread.

// The states, in the order of location.State.
enum { AYRA_OFF = 0, AYRA_ASKING = 1, AYRA_DENIED = 2, AYRA_DISABLED = 3, AYRA_ON = 4 };

@interface AyraLocation : NSObject <CLLocationManagerDelegate>
@property(nonatomic, strong) CLLocationManager *manager; // main queue only
@property(nonatomic, strong) CLLocation *best;           // under the lock
@property(nonatomic) BOOL running;                       // under the lock
@property(nonatomic) BOOL asking;                        // under the lock
@end

static AyraLocation *shared(void) {
	static AyraLocation *l;
	static dispatch_once_t once;
	dispatch_once(&once, ^{
		l = [[AyraLocation alloc] init];
	});
	return l;
}

static CLAuthorizationStatus authorization(void) {
	return [CLLocationManager authorizationStatus];
}

@implementation AyraLocation
- (void)keep:(CLLocation *)l {
	if (l == nil || l.horizontalAccuracy < 0) {
		return;
	}
	@synchronized(self) {
		CLLocation *kept = self.best;
		NSTimeInterval newer = kept == nil ? INFINITY : [l.timestamp timeIntervalSinceDate:kept.timestamp];
		if (kept == nil || newer > 30 || l.horizontalAccuracy < kept.horizontalAccuracy ||
		    (newer > 0 && l.horizontalAccuracy <= kept.horizontalAccuracy * 1.5 + 5)) {
			self.best = l;
		}
	}
}

- (void)locationManager:(CLLocationManager *)manager didUpdateLocations:(NSArray<CLLocation *> *)locations {
	for (CLLocation *l in locations) {
		[self keep:l];
	}
}

- (void)locationManager:(CLLocationManager *)manager didFailWithError:(NSError *)error {
	// kCLErrorLocationUnknown is transient: the manager keeps trying.
}

- (void)answered:(CLLocationManager *)manager {
	CLAuthorizationStatus s = authorization();
	if (s == kCLAuthorizationStatusNotDetermined) {
		return;
	}
	BOOL run;
	@synchronized(self) {
		self.asking = NO;
		run = self.running;
	}
	if (run && (s == kCLAuthorizationStatusAuthorizedWhenInUse || s == kCLAuthorizationStatusAuthorizedAlways)) {
		[manager startUpdatingLocation];
	}
}

- (void)locationManagerDidChangeAuthorization:(CLLocationManager *)manager {
	[self answered:manager];
}

- (void)locationManager:(CLLocationManager *)manager didChangeAuthorizationStatus:(CLAuthorizationStatus)status {
	[self answered:manager];
}
@end

// managerOf is the manager, made on first use; main queue only.
static CLLocationManager *managerOf(AyraLocation *l) {
	if (l.manager == nil) {
		l.manager = [[CLLocationManager alloc] init];
		l.manager.delegate = l;
		l.manager.desiredAccuracy = kCLLocationAccuracyBest;
		l.manager.distanceFilter = kCLDistanceFilterNone;
		l.manager.pausesLocationUpdatesAutomatically = NO;
	}
	return l.manager;
}

const char *ayra_location_start(void) {
	AyraLocation *l = shared();
	switch (authorization()) {
	case kCLAuthorizationStatusNotDetermined: {
		BOOL ask;
		@synchronized(l) {
			ask = !l.asking;
			l.asking = YES;
			l.running = YES; // the updates begin once the person answers yes
		}
		if (ask) {
			dispatch_async(dispatch_get_main_queue(), ^{
				[managerOf(l) requestWhenInUseAuthorization];
			});
		}
		return "asking";
	}
	case kCLAuthorizationStatusDenied:
	case kCLAuthorizationStatusRestricted:
		return "permission_denied";
	default:
		break;
	}
	BOOL begin;
	@synchronized(l) {
		begin = !l.running;
		l.running = YES;
	}
	if (begin) {
		dispatch_async(dispatch_get_main_queue(), ^{
			CLLocationManager *m = managerOf(l);
			[l keep:m.location];
			[m startUpdatingLocation];
		});
	}
	return [CLLocationManager locationServicesEnabled] ? NULL : "disabled";
}

void ayra_location_stop(void) {
	AyraLocation *l = shared();
	@synchronized(l) {
		l.running = NO;
	}
	dispatch_async(dispatch_get_main_queue(), ^{
		BOOL run;
		@synchronized(l) {
			run = l.running;
		}
		if (!run && l.manager != nil) {
			[l.manager stopUpdatingLocation];
		}
	});
}

int ayra_location_state(void) {
	AyraLocation *l = shared();
	BOOL asking, running;
	@synchronized(l) {
		asking = l.asking;
		running = l.running;
	}
	CLAuthorizationStatus a = authorization();
	if (asking && a == kCLAuthorizationStatusNotDetermined) {
		return AYRA_ASKING;
	}
	if (a == kCLAuthorizationStatusDenied || a == kCLAuthorizationStatusRestricted) {
		return AYRA_DENIED;
	}
	if (!running || a == kCLAuthorizationStatusNotDetermined) {
		return AYRA_OFF;
	}
	return [CLLocationManager locationServicesEnabled] ? AYRA_ON : AYRA_DISABLED;
}

char *ayra_location_last(void) {
	AyraLocation *l = shared();
	CLLocation *best;
	@synchronized(l) {
		best = l.best;
	}
	if (best == nil) {
		return NULL;
	}
	long long ms = (long long)([best.timestamp timeIntervalSince1970] * 1000.0);
	// stringWithFormat: is not localized: the decimal point is a point,
	// whatever the device's language.
	NSString *s = [NSString stringWithFormat:@"%.8f;%.8f;%.2f;%lld",
	                                         best.coordinate.latitude, best.coordinate.longitude,
	                                         best.horizontalAccuracy, ms];
	return strdup([s cStringUsingEncoding:NSASCIIStringEncoding]);
}
