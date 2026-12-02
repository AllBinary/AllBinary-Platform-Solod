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
// jpackage org.allbinary.media.image.analysis
// jclass ColorAverage extends Object
// jfield ColorAverage avgRed avgGreen avgBlue
var ColorAverage__sinit int64 = 0
func ColorAverage__clinit() int64 {
	if (ColorAverage__sinit != 0) {
		return 0
	}
	ColorAverage__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func ColorAverage__initFields(this int64) int64 {
	return 0
	return 0
}
func ColorAverage__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ColorAverage__initFields(this)
	jm_setAvgRed_1__hI(this, 0)
	if (jexc != 0) {
		return 0
	}
	jm_setAvgGreen_1__hI(this, 0)
	if (jexc != 0) {
		return 0
	}
	jm_setAvgBlue_1__hI(this, 0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ColorAverage__new_0() int64 {
	ColorAverage__clinit()
	var this int64 = jnew(jcid_ColorAverage, jsize_ColorAverage)
	_ = this
	ColorAverage__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ColorAverage__m_toString_0(this int64) int64 {
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_5edde11301c4, "getAvgRed(): "))
	if (jexc != 0) {
		return 0
	}
	jm_appendfloat_1__hD(l_stringBuffer, jm_getAvgRed_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_NEW_LINE(CommonSeps__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_5edde11301c4, "getAvgRed(): "))
	if (jexc != 0) {
		return 0
	}
	jm_appendfloat_1__hD(l_stringBuffer, jm_getAvgRed_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_NEW_LINE(CommonSeps__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_37b4a34daf13, "getAvgGreen(): "))
	if (jexc != 0) {
		return 0
	}
	jm_appendfloat_1__hD(l_stringBuffer, jm_getAvgGreen_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_NEW_LINE(CommonSeps__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
func ColorAverage__m_getAvgRed_0(this int64) int64 {
	return ColorAverage__uget_avgRed(this)
	return 0
	return 0
}
func ColorAverage__m_setAvgRed_1__pD(this int64, p_avgRed int64) int64 {
	var l_avgRed int64 = p_avgRed
	_ = l_avgRed
	ColorAverage__uset_avgRed(this, l_avgRed)
	return 0
	return 0
}
func ColorAverage__m_getAvgGreen_0(this int64) int64 {
	return ColorAverage__uget_avgGreen(this)
	return 0
	return 0
}
func ColorAverage__m_setAvgGreen_1__pD(this int64, p_avgGreen int64) int64 {
	var l_avgGreen int64 = p_avgGreen
	_ = l_avgGreen
	ColorAverage__uset_avgGreen(this, l_avgGreen)
	return 0
	return 0
}
func ColorAverage__m_getAvgBlue_0(this int64) int64 {
	return ColorAverage__uget_avgBlue(this)
	return 0
	return 0
}
func ColorAverage__m_setAvgBlue_1__pD(this int64, p_avgBlue int64) int64 {
	var l_avgBlue int64 = p_avgBlue
	_ = l_avgBlue
	ColorAverage__uset_avgBlue(this, l_avgBlue)
	return 0
	return 0
}
var jls_5edde11301c4 int64 = 0
var jls_37b4a34daf13 int64 = 0

