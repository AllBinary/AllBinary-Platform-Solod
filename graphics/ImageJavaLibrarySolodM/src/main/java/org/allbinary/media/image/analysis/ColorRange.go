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
// jclass ColorRange extends Object implements ColorRangeInterface
// jfield ColorRange minRed maxRed minGreen maxGreen minBlue maxBlue
var ColorRange__sinit int64 = 0
func ColorRange__clinit() int64 {
	if (ColorRange__sinit != 0) {
		return 0
	}
	ColorRange__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func ColorRange__initFields(this int64) int64 {
	return 0
	return 0
}
func ColorRange__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ColorRange__initFields(this)
	ColorRange__uset_minRed(this, 0)
	ColorRange__uset_maxRed(this, 0)
	ColorRange__uset_minGreen(this, 0)
	ColorRange__uset_maxGreen(this, 0)
	ColorRange__uset_minBlue(this, 0)
	ColorRange__uset_maxBlue(this, 0)
	return 0
	return 0
}
func ColorRange__new_0() int64 {
	ColorRange__clinit()
	var this int64 = jnew(jcid_ColorRange, jsize_ColorRange)
	_ = this
	ColorRange__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ColorRange__m_getMinRed_0(this int64) int64 {
	return ColorRange__uget_minRed(this)
	return 0
	return 0
}
func ColorRange__m_setMinRed_1__pI(this int64, p_minRed int64) int64 {
	var l_minRed int64 = p_minRed
	_ = l_minRed
	ColorRange__uset_minRed(this, l_minRed)
	return 0
	return 0
}
func ColorRange__m_getMaxRed_0(this int64) int64 {
	return ColorRange__uget_maxRed(this)
	return 0
	return 0
}
func ColorRange__m_setMaxRed_1__pI(this int64, p_maxRed int64) int64 {
	var l_maxRed int64 = p_maxRed
	_ = l_maxRed
	ColorRange__uset_maxRed(this, l_maxRed)
	return 0
	return 0
}
func ColorRange__m_getMinGreen_0(this int64) int64 {
	return ColorRange__uget_minGreen(this)
	return 0
	return 0
}
func ColorRange__m_setMinGreen_1__pI(this int64, p_minGreen int64) int64 {
	var l_minGreen int64 = p_minGreen
	_ = l_minGreen
	ColorRange__uset_minGreen(this, l_minGreen)
	return 0
	return 0
}
func ColorRange__m_getMaxGreen_0(this int64) int64 {
	return ColorRange__uget_maxGreen(this)
	return 0
	return 0
}
func ColorRange__m_setMaxGreen_1__pI(this int64, p_maxGreen int64) int64 {
	var l_maxGreen int64 = p_maxGreen
	_ = l_maxGreen
	ColorRange__uset_maxGreen(this, l_maxGreen)
	return 0
	return 0
}
func ColorRange__m_getMinBlue_0(this int64) int64 {
	return ColorRange__uget_minBlue(this)
	return 0
	return 0
}
func ColorRange__m_setMinBlue_1__pI(this int64, p_minBlue int64) int64 {
	var l_minBlue int64 = p_minBlue
	_ = l_minBlue
	ColorRange__uset_minBlue(this, l_minBlue)
	return 0
	return 0
}
func ColorRange__m_getMaxBlue_0(this int64) int64 {
	return ColorRange__uget_maxBlue(this)
	return 0
	return 0
}
func ColorRange__m_setMaxBlue_1__pI(this int64, p_maxBlue int64) int64 {
	var l_maxBlue int64 = p_maxBlue
	_ = l_maxBlue
	ColorRange__uset_maxBlue(this, l_maxBlue)
	return 0
	return 0
}
func ColorRange__m_isInRange_1__pO(this int64, p_color int64) int64 {
	var l_color int64 = p_color
	_ = l_color
	if jt(jb((jt(jb((jt(jb((jt(jb((jt(jb((jt(jb((jm_getRed_0(l_color) >= jm_getMinRed_0(this)))) && jt(jb((jm_getRed_0(l_color) <= jm_getMaxRed_0(this))))))) && jt(jb((jm_getGreen_0(l_color) >= jm_getMinGreen_0(this))))))) && jt(jb((jm_getGreen_0(l_color) <= jm_getMaxGreen_0(this))))))) && jt(jb((jm_getBlue_0(l_color) >= jm_getMinBlue_0(this))))))) && jt(jb((jm_getBlue_0(l_color) <= jm_getMaxBlue_0(this))))))) {
		return 1
	} else {
		return 0
	}
	return 0
	return 0
}
func ColorRange__m_toString_0(this int64) int64 {
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_e261591607dc, "getMinRed(): "))
	if (jexc != 0) {
		return 0
	}
	jm_appendint_1__hI(l_stringBuffer, jm_getMinRed_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_NEW_LINE(CommonSeps__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_4f0bd7be3851, "getMaxRed(): "))
	if (jexc != 0) {
		return 0
	}
	jm_appendint_1__hI(l_stringBuffer, jm_getMaxRed_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_NEW_LINE(CommonSeps__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_f57ea2310ae2, "getMinGreen(): "))
	if (jexc != 0) {
		return 0
	}
	jm_appendint_1__hI(l_stringBuffer, jm_getMinGreen_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_NEW_LINE(CommonSeps__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_76e1e1c2527d, "getMaxGreen(): "))
	if (jexc != 0) {
		return 0
	}
	jm_appendint_1__hI(l_stringBuffer, jm_getMaxGreen_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_NEW_LINE(CommonSeps__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_b2feac054a40, "getMinBlue(): "))
	if (jexc != 0) {
		return 0
	}
	jm_appendint_1__hI(l_stringBuffer, jm_getMinGreen_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_NEW_LINE(CommonSeps__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_b4af97ab2b38, "getMaxBlue(): "))
	if (jexc != 0) {
		return 0
	}
	jm_appendint_1__hI(l_stringBuffer, jm_getMaxBlue_0(this))
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
var jls_e261591607dc int64 = 0
var jls_4f0bd7be3851 int64 = 0
var jls_f57ea2310ae2 int64 = 0
var jls_76e1e1c2527d int64 = 0
var jls_b2feac054a40 int64 = 0
var jls_b4af97ab2b38 int64 = 0

