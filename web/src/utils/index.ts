export function generateAlphanumericKey(length: number = 16): string {
  const charset = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789';
  const randomValues = new Uint8Array(length);
  
  crypto.getRandomValues(randomValues);
  
  let result = '';
  for (let i = 0; i < length; i++) {
    // Use modulo to map the random byte to the charset
    result += charset[randomValues[i] % charset.length];
  }
  
  return result;
}