@import Foundation;
@import Security;

#include <stdlib.h>
#include <string.h>

static NSMutableDictionary *ayra_securestore_query(const char *key) {
	NSString *bundle = NSBundle.mainBundle.bundleIdentifier ?: @"ayra";
	NSString *service = [bundle stringByAppendingString:@".ayra.securestore"];
	return [@{
		(__bridge id)kSecClass: (__bridge id)kSecClassGenericPassword,
		(__bridge id)kSecAttrService: service,
		(__bridge id)kSecAttrAccount: [NSString stringWithUTF8String:key],
	} mutableCopy];
}

int ayra_securestore_put(const char *key, const void *data, int len) {
	NSMutableDictionary *query = ayra_securestore_query(key);
	NSDictionary *attributes = @{
		(__bridge id)kSecValueData: [NSData dataWithBytes:data length:(NSUInteger)len],
		(__bridge id)kSecAttrAccessible: (__bridge id)kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly,
	};
	OSStatus status = SecItemUpdate((__bridge CFDictionaryRef)query, (__bridge CFDictionaryRef)attributes);
	if (status == errSecItemNotFound) {
		[query addEntriesFromDictionary:attributes];
		status = SecItemAdd((__bridge CFDictionaryRef)query, NULL);
	}
	return (int)status;
}

int ayra_securestore_get(const char *key, void **out, int *len) {
	NSMutableDictionary *query = ayra_securestore_query(key);
	query[(__bridge id)kSecReturnData] = @YES;
	query[(__bridge id)kSecMatchLimit] = (__bridge id)kSecMatchLimitOne;
	CFTypeRef result = NULL;
	OSStatus status = SecItemCopyMatching((__bridge CFDictionaryRef)query, &result);
	if (status != errSecSuccess) {
		return (int)status;
	}
	NSData *data = (__bridge_transfer NSData *)result;
	*len = (int)data.length;
	*out = malloc(data.length > 0 ? data.length : 1);
	if (data.length > 0) {
		memcpy(*out, data.bytes, data.length);
	}
	return 0;
}

int ayra_securestore_delete(const char *key) {
	OSStatus status = SecItemDelete((__bridge CFDictionaryRef)ayra_securestore_query(key));
	return status == errSecItemNotFound ? 0 : (int)status;
}
