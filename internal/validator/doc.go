// Package validator validates forms: a form struct embeds Validator and
// records its errors with CheckField.
//
// # Common passwords
//
// CheckNewPassword refuses the passwords in common_passwords.txt, the NCSC's
// list of the 100,000 most common passwords from Have I Been Pwned, as
// published in SecLists (MIT licence):
// https://github.com/danielmiessler/SecLists/blob/60e43f4d2b0251330ff18ea4fa76aabec0515dcb/Passwords/Common-Credentials/100k-most-used-passwords-NCSC.txt
//
// The file keeps the entries of 8 to 256 characters (shorter ones already fail
// the length check), NFKC-normalized and lowercased like the lookup,
// deduplicated and sorted bytewise so the list can be binary searched. A sorted
// slice takes a fraction of the memory a map would. Regenerate it with:
//
//	perl -MUnicode::Normalize -CSD -ne 'chomp; $_ = lc NFKC $_; print "$_\n" if length() >= 8 && length() <= 256' \
//		100k-most-used-passwords-NCSC.txt | LC_ALL=C sort -u > common_passwords.txt
package validator
