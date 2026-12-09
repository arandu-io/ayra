package io.arandu.ayra.securestore;

import android.content.Context;
import android.security.keystore.KeyGenParameterSpec;
import android.security.keystore.KeyPermanentlyInvalidatedException;
import android.security.keystore.KeyProperties;

import java.io.ByteArrayOutputStream;
import java.io.File;
import java.io.FileInputStream;
import java.io.FileOutputStream;
import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.security.GeneralSecurityException;
import java.security.KeyStore;
import java.security.MessageDigest;
import java.security.UnrecoverableKeyException;

import javax.crypto.AEADBadTagException;
import javax.crypto.Cipher;
import javax.crypto.KeyGenerator;
import javax.crypto.SecretKey;
import javax.crypto.spec.GCMParameterSpec;

/**
 * The Java half of package securestore. Each value is sealed with AES-256-GCM
 * under one key that lives in the Android Keystore and never leaves it, with
 * the value's name as associated data, and written to its own file in the
 * application's no-backup directory: version (1 byte), IV length (1 byte),
 * IV, then the ciphertext with its 16-byte tag. The file is named by the
 * SHA-256 of the value's name, so the names are not on disk either.
 */
public final class AyraSecureStore {
	private static final String KEYSTORE = "AndroidKeyStore";
	private static final String ALIAS = "io.arandu.ayra.securestore";
	private static final String TRANSFORMATION = "AES/GCM/NoPadding";
	private static final byte VERSION = 1;
	private static final int TAG_BITS = 128;

	private AyraSecureStore() {}

	public static synchronized void put(Context context, String name, byte[] value) throws GeneralSecurityException, IOException {
		Cipher cipher = Cipher.getInstance(TRANSFORMATION);
		cipher.init(Cipher.ENCRYPT_MODE, key(true));
		cipher.updateAAD(name.getBytes(StandardCharsets.UTF_8));
		byte[] iv = cipher.getIV();
		byte[] sealed = cipher.doFinal(value);

		ByteArrayOutputStream out = new ByteArrayOutputStream(2 + iv.length + sealed.length);
		out.write(VERSION);
		out.write(iv.length);
		out.write(iv);
		out.write(sealed);

		File file = file(context, name);
		File tmp = new File(file.getPath() + ".tmp");
		FileOutputStream stream = new FileOutputStream(tmp);
		try {
			stream.write(out.toByteArray());
			stream.getFD().sync();
		} finally {
			stream.close();
		}
		if (!tmp.renameTo(file)) {
			tmp.delete();
			throw new IOException("securestore: could not replace " + file.getName());
		}
	}

	/** get answers the value, or null when there is none or it no longer opens. */
	public static synchronized byte[] get(Context context, String name) throws GeneralSecurityException, IOException {
		File file = file(context, name);
		if (!file.exists()) {
			return null;
		}
		byte[] all = read(file);
		SecretKey key;
		try {
			key = key(false);
		} catch (UnrecoverableKeyException e) {
			// The key is gone for good (the lock screen was removed, the
			// data restored elsewhere): nothing sealed under it opens again.
			KeyStore store = KeyStore.getInstance(KEYSTORE);
			store.load(null);
			store.deleteEntry(ALIAS);
			key = null;
		}
		if (key == null || all.length < 2 || all[0] != VERSION) {
			file.delete();
			return null;
		}
		int ivLength = all[1] & 0xff;
		if (ivLength == 0 || all.length < 2 + ivLength + TAG_BITS / 8) {
			file.delete();
			return null;
		}
		try {
			Cipher cipher = Cipher.getInstance(TRANSFORMATION);
			cipher.init(Cipher.DECRYPT_MODE, key, new GCMParameterSpec(TAG_BITS, all, 2, ivLength));
			cipher.updateAAD(name.getBytes(StandardCharsets.UTF_8));
			return cipher.doFinal(all, 2 + ivLength, all.length - 2 - ivLength);
		} catch (AEADBadTagException | KeyPermanentlyInvalidatedException e) {
			file.delete();
			return null;
		}
	}

	public static synchronized void delete(Context context, String name) throws GeneralSecurityException, IOException {
		File file = file(context, name);
		if (file.exists() && !file.delete()) {
			throw new IOException("securestore: could not delete " + file.getName());
		}
	}

	/** key answers the store's key, made on first use when create is true. */
	private static SecretKey key(boolean create) throws GeneralSecurityException, IOException {
		KeyStore store = KeyStore.getInstance(KEYSTORE);
		store.load(null);
		SecretKey key = (SecretKey) store.getKey(ALIAS, null);
		if (key != null || !create) {
			return key;
		}
		KeyGenerator generator = KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, KEYSTORE);
		generator.init(new KeyGenParameterSpec.Builder(ALIAS,
				KeyProperties.PURPOSE_ENCRYPT | KeyProperties.PURPOSE_DECRYPT)
				.setBlockModes(KeyProperties.BLOCK_MODE_GCM)
				.setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE)
				.setKeySize(256)
				.setRandomizedEncryptionRequired(true)
				.build());
		return generator.generateKey();
	}

	private static File file(Context context, String name) throws GeneralSecurityException {
		File dir = new File(context.getNoBackupFilesDir(), "ayra-securestore");
		if (!dir.isDirectory()) {
			dir.mkdirs();
		}
		byte[] digest = MessageDigest.getInstance("SHA-256").digest(name.getBytes(StandardCharsets.UTF_8));
		StringBuilder hex = new StringBuilder(digest.length * 2);
		for (byte b : digest) {
			hex.append(String.format("%02x", b & 0xff));
		}
		return new File(dir, hex.toString());
	}

	private static byte[] read(File file) throws IOException {
		FileInputStream in = new FileInputStream(file);
		try {
			ByteArrayOutputStream out = new ByteArrayOutputStream((int) file.length());
			byte[] buf = new byte[4096];
			for (int n; (n = in.read(buf)) > 0; ) {
				out.write(buf, 0, n);
			}
			return out.toByteArray();
		} finally {
			in.close();
		}
	}
}
