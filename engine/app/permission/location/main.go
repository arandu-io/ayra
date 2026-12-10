/*
Package location implements permissions to read where the device is while the
application is in use. Package github.com/arandu-io/ayra/location imports it.

# Android

The manifest entries come from the android directory of package
github.com/arandu-io/ayra/location, which the packager merges when that
package is in the graph:

	<uses-permission android:name="android.permission.ACCESS_FINE_LOCATION"/>
	<uses-permission android:name="android.permission.ACCESS_COARSE_LOCATION"/>

Both are "dangerous" permissions, asked together: Android 12 and later refuse
the precise one asked alone, and let the person answer with the approximate
one. ACCESS_BACKGROUND_LOCATION is never declared: the position is read only
while the application is in use.

# iOS

The application's Info.plist needs NSLocationWhenInUseUsageDescription, the
sentence the system shows when it asks. The packager writes it when this
package is in the graph, from the -placeholder of the key's own name.
*/
package location
