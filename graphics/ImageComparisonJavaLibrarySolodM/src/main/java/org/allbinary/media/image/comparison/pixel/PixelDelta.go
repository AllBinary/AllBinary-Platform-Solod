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
// jpackage org.allbinary.media.image.comparison.pixel
// jclass PixelDelta extends Object implements CacheableInterface
// jfield PixelDelta point colorDelta key
var PixelDelta__sinit int64 = 0
func PixelDelta__clinit() int64 {
	if (PixelDelta__sinit != 0) {
		return 0
	}
	PixelDelta__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func PixelDelta__initFields(this int64) int64 {
	return 0
	return 0
}
func PixelDelta__init_2(this int64, p_point int64, p_colorDelta int64) int64 {
	var l_point int64 = p_point
	_ = l_point
	var l_colorDelta int64 = p_colorDelta
	_ = l_colorDelta
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PixelDelta__initFields(this)
	jm_setPoint_1__hO(this, l_point)
	if (jexc != 0) {
		return 0
	}
	jm_setColorDelta_1__hO(this, l_colorDelta)
	if (jexc != 0) {
		return 0
	}
	PixelDelta__uset_key(this, PixelDelta__s_getKey_2__hOO(jm_getPoint_0(this), jm_getColorDelta_0(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PixelDelta__new_2(p_point int64, p_colorDelta int64) int64 {
	PixelDelta__clinit()
	var this int64 = jnew(jcid_PixelDelta, jsize_PixelDelta)
	_ = this
	PixelDelta__init_2(this, p_point, p_colorDelta)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PixelDelta__m_getKey_0(this int64) int64 {
	return PixelDelta__uget_key(this)
	return 0
	return 0
}
func PixelDelta__s_getKey_2__pOO(p_point int64, p_colorDelta int64) int64 {
	PixelDelta__clinit()
	var l_point int64 = p_point
	_ = l_point
	var l_colorDelta int64 = p_colorDelta
	_ = l_colorDelta
	return jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_appendint_1__hI(StringMaker__new_0(), jm_hashCode_1__hO(TsUtil__s_getInstance_0(), l_point)), jgetf_UNDERSCORE(CommonSeps__s_getInstance_0())), jm_toString_0(jm_getKey_0(l_colorDelta))))
	return 0
	return 0
}
func PixelDelta__m_getPoint_0(this int64) int64 {
	return PixelDelta__uget_point(this)
	return 0
	return 0
}
func PixelDelta__m_setPoint_1__pO(this int64, p_point int64) int64 {
	var l_point int64 = p_point
	_ = l_point
	PixelDelta__uset_point(this, l_point)
	return 0
	return 0
}
func PixelDelta__m_getColorDelta_0(this int64) int64 {
	return PixelDelta__uget_colorDelta(this)
	return 0
	return 0
}
func PixelDelta__m_setColorDelta_1__pO(this int64, p_colorDelta int64) int64 {
	var l_colorDelta int64 = p_colorDelta
	_ = l_colorDelta
	PixelDelta__uset_colorDelta(this, l_colorDelta)
	return 0
	return 0
}
func PixelDelta__m_toString_0(this int64) int64 {
	return jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_76c629515d1d, "PixelDelta: Point: ")), jm_toString_0(PixelDelta__uget_point(this))), jgetf_SPACE(CommonSeps__s_getInstance_0())), jm_toString_0(PixelDelta__uget_colorDelta(this))))
	return 0
	return 0
}
var jls_76c629515d1d int64 = 0

