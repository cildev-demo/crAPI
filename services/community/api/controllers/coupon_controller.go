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

package controllers

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"

	"crapi.proj/goservice/api/auth"
	"crapi.proj/goservice/api/models"
	"crapi.proj/goservice/api/responses"
	jwt "github.com/dgrijalva/jwt-go"
	"go.mongodb.org/mongo-driver/bson"
)

// AddNewCoupon Coupon add coupon in database
// @params ResponseWriter, Request
// Server have database connection
func (s *Server) AddNewCoupon(w http.ResponseWriter, r *http.Request) {
	tokenString := auth.ExtractToken(r)
	token, _, err := new(jwt.Parser).ParseUnverified(tokenString, jwt.MapClaims{})
	if err != nil {
		responses.ERROR(w, http.StatusForbidden, errors.New("forbidden"))
		return
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		responses.ERROR(w, http.StatusForbidden, errors.New("forbidden"))
		return
	}
	role, ok := claims["role"].(string)
	if !ok || role != "admin" {
		responses.ERROR(w, http.StatusForbidden, errors.New("forbidden"))
		return
	}
	body, err := io.ReadAll(r.Body)
	defer func() {
		if err := r.Body.Close(); err != nil {
			log.Println("Error closing request body:", err)
		}
	}()
	if err != nil {
		responses.ERROR(w, http.StatusBadRequest, err)
		return
	}
	coupon := models.Coupon{}
	err = json.Unmarshal(body, &coupon)
	if err != nil {
		responses.ERROR(w, http.StatusBadRequest, err)
		return
	}
	coupon.Prepare()

	existingCoupon, err := models.ValidateCode(s.Client, s.DB, bson.M{"coupon_code": coupon.CouponCode})
	if err == nil && existingCoupon.CouponCode != "" {
		responses.ERROR(w, http.StatusConflict, fmt.Errorf("coupon code already exists"))
		return
	}

	savedCoupon, er := models.SaveCoupon(s.Client, coupon)
	if er != nil {
		responses.ERROR(w, http.StatusInternalServerError, er)
		return
	}
	if savedCoupon.CouponCode != "" {
		responses.JSON(w, http.StatusOK, "Coupon added in database!")
	}

}

// ValidateCoupon Coupon check coupon in database, if coupon code is valid it returns
// @return
// @params ResponseWriter, Request
// Server have database connection
func (s *Server) ValidateCoupon(w http.ResponseWriter, r *http.Request) {

	var couponBody struct {
		CouponCode string `json:"coupon_code"`
	}

	body, err := io.ReadAll(r.Body)
	defer func() {
		if err := r.Body.Close(); err != nil {
			log.Println("Error closing request body:", err)
		}
	}()
	if err != nil {
		responses.ERROR(w, http.StatusBadRequest, err)
		log.Println("No payload for ValidateCoupon", err)
		return
	}
	err = json.Unmarshal(body, &couponBody)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		log.Println("Failed to read json body", err)
		return
	}
	couponData, err := models.ValidateCode(s.Client, s.DB, bson.M{"coupon_code": couponBody.CouponCode})

	if err != nil {
		log.Println("Error fetching Coupon", couponData, err)
		responses.ERROR(w, http.StatusInternalServerError, errors.New("invalid coupon code"))
		return
	}
	responses.JSON(w, http.StatusOK, couponData)
}
