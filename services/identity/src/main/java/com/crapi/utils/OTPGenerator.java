/*
 * Licensed under the Apache License, Version 2.0 (the “License”);
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *         http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an “AS IS” BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package com.crapi.utils;

import java.security.SecureRandom;
import org.springframework.stereotype.Component;

@Component
public class OTPGenerator {

  public static String num = "0123456789";

  private static final SecureRandom SECURE_RANDOM = new SecureRandom();

  /**
   * @param length
   * @return generate random otp for forgot password
   */
  public static String generateRandom(int length) {
    StringBuilder otp = new StringBuilder(length);
    for (int i = 0; i < length; i++) {
      otp.append(randomNumber(num));
    }

    return otp.toString();
  }

  public static String randomNumber(String characters) {
    int n = num.length();
    int r = SECURE_RANDOM.nextInt(n);
    return num.substring(r, r + 1);
  }
}
