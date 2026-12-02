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
// jpackage org.allbinary.business.user.commerce.money
// jclass Money extends Object
// jfield Money units DEFAULT_CURRENCY
var Money__sinit int64 = 0
func Money__clinit() int64 {
	if (Money__sinit != 0) {
		return 0
	}
	Money__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func Money__initFields(this int64) int64 {
	Money__uset_DEFAULT_CURRENCY(this, jr_literal(&jls_efd1c61c9972, "USD"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Money__init_1(this int64, p_money int64) int64 {
	var l_money int64 = p_money
	_ = l_money
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	Money__initFields(this)
	Money__uset_units(this, Long__new_1(jm_getUnits_0(l_money)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Money__new_1(p_money int64) int64 {
	Money__clinit()
	var this int64 = jnew(jcid_Money, jsize_Money)
	_ = this
	Money__init_1(this, p_money)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func Money__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	Money__initFields(this)
	Money__uset_units(this, Long__new_1(0))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Money__new_0() int64 {
	Money__clinit()
	var this int64 = jnew(jcid_Money, jsize_Money)
	_ = this
	Money__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func Money__init_b_1(this int64, p_usDollarStr int64) int64 {
	var l_usDollarStr int64 = p_usDollarStr
	_ = l_usDollarStr
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	Money__initFields(this)
	if jt(jb((jt(jb((l_usDollarStr != 0))) && jt(jm_isNumber_1__hS(StringValidationUtil__s_getInstance_0(), l_usDollarStr))))) {
		Money__uset_units(this, Long__new_1(Money__u_convertUsdToUnits_1__hS(this, l_usDollarStr)))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func Money__new_b_1(p_usDollarStr int64) int64 {
	Money__clinit()
	var this int64 = jnew(jcid_Money, jsize_Money)
	_ = this
	Money__init_b_1(this, p_usDollarStr)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func Money__init_c_1(this int64, p_units int64) int64 {
	var l_units int64 = p_units
	_ = l_units
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	Money__initFields(this)
	Money__uset_units(this, Long__new_1(l_units))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Money__new_c_1(p_units int64) int64 {
	Money__clinit()
	var this int64 = jnew(jcid_Money, jsize_Money)
	_ = this
	Money__init_c_1(this, p_units)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func Money__m_isValid_0(this int64) int64 {
	if jt(jb((jt(jb((jt(jb((Money__uget_units(this) != 0))) && jt(jb((jm_longValue_0(Money__uget_units(this)) > 0)))))) && jt(jb((jm_longValue_0(Money__uget_units(this)) < Long__sget_MAX_VALUE())))))) {
		return 1
	} else {
		return 0
	}
	return 0
	return 0
}
func Money__m_add_1__pO(this int64, p_moreMoney int64) int64 {
	var l_moreMoney int64 = p_moreMoney
	_ = l_moreMoney
	jm_add_1__hS(this, jm_toString_0(l_moreMoney))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Money__m_add_1__pS(this int64, p_usDollarStr int64) int64 {
	var l_usDollarStr int64 = p_usDollarStr
	_ = l_usDollarStr
	Money__uset_units(this, Long__new_1(jladd(jm_longValue_0(Money__uget_units(this)), Money__u_convertUsdToUnits_1__hS(this, l_usDollarStr))))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Money__m_subtract_1__pS(this int64, p_usDollarStr int64) int64 {
	var l_usDollarStr int64 = p_usDollarStr
	_ = l_usDollarStr
	Money__uset_units(this, Long__new_1(jlsub(jm_longValue_0(Money__uget_units(this)), Money__u_convertUsdToUnits_1__hS(this, l_usDollarStr))))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Money__m_multiply_1__pO(this int64, p_multiplier int64) int64 {
	var l_multiplier int64 = p_multiplier
	_ = l_multiplier
	Money__uset_units(this, Long__new_1(jm_longValue_0(Float__new_1(jd2f(jd((jf(jd2f(jl2d(jm_longValue_0(Money__uget_units(this))))) * jf(jm_floatValue_0(l_multiplier)))))))))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Money__m_multiply_1__pI(this int64, p_multiplier int64) int64 {
	var l_multiplier int64 = p_multiplier
	_ = l_multiplier
	Money__uset_units(this, Long__new_1(jlmul(jm_longValue_0(Money__uget_units(this)), l_multiplier)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Money__m_convertUnitsTo_1__pS(this int64, p_currency int64) int64 {
	var l_currency int64 = p_currency
	_ = l_currency
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jm_compareTo_1__hS(l_currency, Money__uget_DEFAULT_CURRENCY(this)) == 0))) {
		var l_dollar int64 = jldiv(jm_longValue_0(Money__uget_units(this)), 100)
		_ = l_dollar
		if (jexc != 0) {
			return 0
		}
		var l_cents int64 = jlsub(jm_longValue_0(Money__uget_units(this)), (jlmul(l_dollar, 100)))
		_ = l_cents
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jm_toString_0(Long__new_1(l_dollar)))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jgetf_EXTENSION_SEP(AbPathData__s_getInstance_0()))
		if (jexc != 0) {
			return 0
		}
		if jt(jb((l_cents < 10))) {
			jm_append_1__hS(l_stringBuffer, jgetf_ZERO(CommonPhoneStrings__s_getInstance_0()))
			if (jexc != 0) {
				return 0
			}
		}
		jm_append_1__hS(l_stringBuffer, jm_toString_0(Long__new_1(l_cents)))
		if (jexc != 0) {
			return 0
		}
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
func Money__m_convertUsdToUnits_1__pS(this int64, p_usDollarStr int64) int64 {
	var l_usDollarStr int64 = p_usDollarStr
	_ = l_usDollarStr
	var l_localUnit int64 = 0
	_ = l_localUnit
	var l_index int64 = jm_indexOf_1__hS(l_usDollarStr, jgetf_EXTENSION_SEP(AbPathData__s_getInstance_0()))
	_ = l_index
	if (jexc != 0) {
		return 0
	}
	var l_stringUtil int64 = StringUtil__s_getInstance_0()
	_ = l_stringUtil
	if (jexc != 0) {
		return 0
	}
	var l_dollarStr int64 = jgetf_EMPTY_STRING(l_stringUtil)
	_ = l_dollarStr
	var l_centsStr int64 = jgetf_EMPTY_STRING(l_stringUtil)
	_ = l_centsStr
	if jt(jb((l_index < 1))) {
		l_dollarStr = jr_newString1(l_usDollarStr)
		if (jexc != 0) {
			return 0
		}
		l_centsStr = jr_literal(&jls_c693c588e379, "00")
	} else {
		l_dollarStr = jr_newString1(jm_substring_2__hII(l_usDollarStr, 0, l_index))
		if (jexc != 0) {
			return 0
		}
		l_centsStr = jr_newString1(jm_substring_1__hI(l_usDollarStr, ji((l_index + 1))))
		if (jexc != 0) {
			return 0
		}
	}
	l_localUnit = jm_longValue_0(Long__new_1(jlmul(jm_longValue_0(Long__new_1(l_dollarStr)), 100)))
	if (jexc != 0) {
		return 0
	}
	l_localUnit = jladd(l_localUnit, jm_longValue_0(Long__new_1(l_centsStr)))
	if (jexc != 0) {
		return 0
	}
	return l_localUnit
	return 0
	return 0
}
func Money__m_getUnits_0(this int64) int64 {
	return jm_longValue_0(Money__uget_units(this))
	return 0
	return 0
}
func Money__m_getUnitsLong_0(this int64) int64 {
	return Money__uget_units(this)
	return 0
	return 0
}
func Money__m_toString_0(this int64) int64 {
	return jr_newString1(Money__u_convertUnitsTo_1__hS(this, Money__uget_DEFAULT_CURRENCY(this)))
	return 0
	return 0
}
var jls_efd1c61c9972 int64 = 0
var jls_c693c588e379 int64 = 0

