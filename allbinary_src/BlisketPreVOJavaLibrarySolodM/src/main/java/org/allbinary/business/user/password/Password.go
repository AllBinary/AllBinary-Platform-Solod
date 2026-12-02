//
// *
// * AllBinary Open License Version 1
// * Copyright (c) 2011 AllBinary
// * 
// * By agreeing to this license you and any business entity you represent are
// * legally bound to the AllBinary Open License Version 1 legal agreement.
// * 
// * You may obtain the AllBinary Open License Version 1 legal agreement from
// * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// * 
// * Created By: Travis Berthelot
// *  
// 
// Generated Code Do Not Modify
// jpackage org.allbinary.business.user.password
// jclass Password extends Object
// jfield Password logUtil password
var Password__sinit int64 = 0
func Password__clinit() int64 {
	if (Password__sinit != 0) {
		return 0
	}
	Password__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func Password__initFields(this int64) int64 {
	Password__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Password__init_1(this int64, p_password int64) int64 {
	var l_password int64 = p_password
	_ = l_password
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	Password__initFields(this)
	Password__uset_password(this, l_password)
	return 0
	return 0
}
func Password__new_1(p_password int64) int64 {
	Password__clinit()
	var this int64 = jnew(jcid_Password, jsize_Password)
	_ = this
	Password__init_1(this, p_password)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func Password__m_set_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	Password__uset_password(this, l_value)
	return 0
	return 0
}
func Password__m_get_0(this int64) int64 {
	return Password__uget_password(this)
	return 0
	return 0
}
func Password__m_isValid_0(this int64) int64 {
	var l_commonStrings int64 = CommonStrings__s_getInstance_0()
	_ = l_commonStrings
	if (jexc != 0) {
		return 0
	}
	for {
		var l_valid int64 = 1
		_ = l_valid
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VALIDATION(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(Password__uget_logUtil(this), jr_concat(jr_literal(&jls_311509bd866a, "Password: "), Password__uget_password(this)), this, jgetf_IS_VALID(l_commonStrings))
			if (jexc != 0) {
				break
			}
		}
		if jt(jnot(jm_isValidRequired_3__hSII(StringValidationUtil__s_getInstance_0(), Password__uget_password(this), 6, UserData__sget_MAXLEN()))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VALIDATION(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(Password__uget_logUtil(this), jr_literal(&jls_c2fd4e3a8b25, "Password is invalid"), this, jgetf_IS_VALID(l_commonStrings))
				if (jexc != 0) {
					break
				}
			}
			l_valid = 0
		}
		return l_valid
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VALIDATIONERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSSSU(Password__uget_logUtil(this), jr_literal(&jls_802081ef9e75, "Failed to validate form"), jr_literal(&jls_f79a2d4160d7, "Password"), jgetf_IS_VALID(l_commonStrings), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Password__m_getValidationInfo_0(this int64) int64 {
	if jt(jnot(jm_isValidRequired_3__hSII(StringValidationUtil__s_getInstance_0(), Password__uget_password(this), 6, UserData__sget_MAXLEN()))) {
		return jr_literal(&jls_566e24ade1c1, "Please enter a Password with more than 6 characters.<br />")
	}
	var l_stringUtil int64 = StringUtil__s_getInstance_0()
	_ = l_stringUtil
	if (jexc != 0) {
		return 0
	}
	return jgetf_EMPTY_STRING(l_stringUtil)
	return 0
	return 0
}
func Password__m_toVector_1__pS(this int64, p_secret int64) int64 {
	var l_secret int64 = p_secret
	_ = l_secret
	Password__uset_password(this, jm_getNonNull_1__hS(StringUtil__s_getInstance_0(), Password__uget_password(this)))
	if (jexc != 0) {
		return 0
	}
	var l_random int64 = jm_nextInt_1__hI(Random__new_0(), SuperCrypt__sget_KEYMAX())
	_ = l_random
	if (jexc != 0) {
		return 0
	}
	var l_vector int64 = BasicArrayListD__new_0()
	_ = l_vector
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_vector, jm_toString_0(Integer__new_1(l_random)))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_vector, l_secret)
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hU(l_vector, jm_encrypt_1__hS(SuperCrypt__new_1(l_random), Password__uget_password(this)))
	if (jexc != 0) {
		return 0
	}
	return l_vector
	return 0
	return 0
}
func Password__m_toHashMap_1__pS(this int64, p_secret int64) int64 {
	var l_secret int64 = p_secret
	_ = l_secret
	Password__uset_password(this, jm_getNonNull_1__hS(StringUtil__s_getInstance_0(), Password__uget_password(this)))
	if (jexc != 0) {
		return 0
	}
	var l_values int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_values
	if (jexc != 0) {
		return 0
	}
	var l_random int64 = jm_nextInt_1__hI(Random__new_0(), SuperCrypt__sget_KEYMAX())
	_ = l_random
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_values, jgetf_ENCRYPTION(EntryData__s_getInstance_0()), jm_toString_0(Integer__new_1(l_random)))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_values, UserData__sget_SECRET(), l_secret)
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSU(l_values, UserData__sget_PASSWORD(), jm_encrypt_1__hS(SuperCrypt__new_1(l_random), Password__uget_password(this)))
	if (jexc != 0) {
		return 0
	}
	return l_values
	return 0
	return 0
}
var jls_311509bd866a int64 = 0
var jls_c2fd4e3a8b25 int64 = 0
var jls_802081ef9e75 int64 = 0
var jls_f79a2d4160d7 int64 = 0
var jls_566e24ade1c1 int64 = 0

