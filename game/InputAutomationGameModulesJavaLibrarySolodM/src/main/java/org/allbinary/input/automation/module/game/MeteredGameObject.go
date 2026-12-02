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
// jpackage org.allbinary.input.automation.module.game
// jclass MeteredGameObject extends Object implements MeteredGameObjectInterface
// jfield MeteredGameObject ratios good dropping minX maxX y size RATIOS_LABEL IS_GOOD_LABEL IS_DROPPPING_LABEL
var MeteredGameObject__sinit int64 = 0
func MeteredGameObject__clinit() int64 {
	if (MeteredGameObject__sinit != 0) {
		return 0
	}
	MeteredGameObject__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func MeteredGameObject__initFields(this int64) int64 {
	MeteredGameObject__uset_good(this, 0)
	if (jexc != 0) {
		return 0
	}
	MeteredGameObject__uset_dropping(this, 0)
	if (jexc != 0) {
		return 0
	}
	MeteredGameObject__uset_RATIOS_LABEL(this, jr_literal(&jls_f2c3e0c677eb, "Ratios: "))
	if (jexc != 0) {
		return 0
	}
	MeteredGameObject__uset_IS_GOOD_LABEL(this, jr_literal(&jls_b1ed2e1b9d44, "isGood: "))
	if (jexc != 0) {
		return 0
	}
	MeteredGameObject__uset_IS_DROPPPING_LABEL(this, jr_literal(&jls_0f968dd3af7f, "isDropping: "))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MeteredGameObject__init_4(this int64, p_bufferedImage int64, p_minX int64, p_maxX int64, p_y int64) int64 {
	var l_bufferedImage int64 = p_bufferedImage
	_ = l_bufferedImage
	var l_minX int64 = p_minX
	_ = l_minX
	var l_maxX int64 = p_maxX
	_ = l_maxX
	var l_y int64 = p_y
	_ = l_y
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MeteredGameObject__initFields(this)
	jm_setRatios_1__hA(this, jr_newArray(jr_alen(l_bufferedImage)))
	if (jexc != 0) {
		return 0
	}
	jm_setMinX_1__hO(this, l_minX)
	if (jexc != 0) {
		return 0
	}
	jm_setMaxX_1__hO(this, l_maxX)
	if (jexc != 0) {
		return 0
	}
	jm_setY_1__hO(this, l_y)
	if (jexc != 0) {
		return 0
	}
	jm_setSize_1__hU(this, jlsub(l_maxX, l_minX))
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N67251 bool = true
		_ = jfirst_N67251
		for {
			if (!jfirst_N67251) {
				l_index = ji((l_index + 1))
			}
			jfirst_N67251 = false
			if (!jt(jb((l_index < jr_alen(l_bufferedImage))))) {
				break
			}
			var l_nominator int64 = GraphicsAnalysisUtil__s_getNominator_4__hOOOO(jr_aget(l_bufferedImage, l_index), jm_getMinX_0(this), jm_getMaxX_0(this), jm_getY_0(this))
			_ = l_nominator
			if (jexc != 0) {
				break
			}
			jr_aset(jm_getRatios_0(this), l_index, Double__new_1(jd((jf(l_nominator) / jf(jm_getSize_0(this))))))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jf(jm_doubleValue_0(jr_aget(jm_getRatios_0(this), ji((jr_alen(l_bufferedImage) - 1))))) > jf(jd(0.93))))) {
		jm_setGood_1__hZ(this, 1)
		if (jexc != 0) {
			return 0
		}
	} else {
		jm_setGood_1__hZ(this, 0)
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jb((jf(jm_doubleValue_0(jr_aget(jm_getRatios_0(this), ji((jr_alen(l_bufferedImage) - 1))))) < jf(jm_doubleValue_0(jr_aget(jm_getRatios_0(this), 0)))))) {
		jm_setDropping_1__hZ(this, 1)
		if (jexc != 0) {
			return 0
		}
	} else {
		jm_setDropping_1__hZ(this, 0)
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func MeteredGameObject__new_4(p_bufferedImage int64, p_minX int64, p_maxX int64, p_y int64) int64 {
	MeteredGameObject__clinit()
	var this int64 = jnew(jcid_MeteredGameObject, jsize_MeteredGameObject)
	_ = this
	MeteredGameObject__init_4(this, p_bufferedImage, p_minX, p_maxX, p_y)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MeteredGameObject__m_isGood_0(this int64) int64 {
	return MeteredGameObject__uget_good(this)
	return 0
	return 0
}
func MeteredGameObject__m_setGood_1__pZ(this int64, p_good int64) int64 {
	var l_good int64 = p_good
	_ = l_good
	MeteredGameObject__uset_good(this, l_good)
	return 0
	return 0
}
func MeteredGameObject__m_isDropping_0(this int64) int64 {
	return MeteredGameObject__uget_dropping(this)
	return 0
	return 0
}
func MeteredGameObject__m_setDropping_1__pZ(this int64, p_dropping int64) int64 {
	var l_dropping int64 = p_dropping
	_ = l_dropping
	MeteredGameObject__uset_dropping(this, l_dropping)
	return 0
	return 0
}
func MeteredGameObject__m_getRatios_0(this int64) int64 {
	return MeteredGameObject__uget_ratios(this)
	return 0
	return 0
}
func MeteredGameObject__m_toString_0(this int64) int64 {
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	var l_commonSeps int64 = CommonSeps__s_getInstance_0()
	_ = l_commonSeps
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_NEW_LINE(l_commonSeps))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, MeteredGameObject__uget_RATIOS_LABEL(this))
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N68308 bool = true
		_ = jfirst_N68308
		for {
			if (!jfirst_N68308) {
				l_index = ji((l_index + 1))
			}
			jfirst_N68308 = false
			if (!jt(jb((l_index < jr_alen(jm_getRatios_0(this)))))) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_toString_0(jr_aget(jm_getRatios_0(this), l_index)))
			if (jexc != 0) {
				break
			}
			if jt(jb((l_index < ji((jr_alen(jm_getRatios_0(this)) - 1))))) {
				jm_append_1__hS(l_stringBuffer, jgetf_COMMA_SEP(l_commonSeps))
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_NEW_LINE(l_commonSeps))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, MeteredGameObject__uget_IS_GOOD_LABEL(this))
	if (jexc != 0) {
		return 0
	}
	jm_appendboolean_1__hZ(l_stringBuffer, jm_isGood_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_NEW_LINE(l_commonSeps))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, MeteredGameObject__uget_IS_DROPPPING_LABEL(this))
	if (jexc != 0) {
		return 0
	}
	jm_appendboolean_1__hZ(l_stringBuffer, jm_isDropping_0(this))
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
func MeteredGameObject__m_setRatios_1__pA(this int64, p_ratios int64) int64 {
	var l_ratios int64 = p_ratios
	_ = l_ratios
	MeteredGameObject__uset_ratios(this, l_ratios)
	return 0
	return 0
}
func MeteredGameObject__m_getMinX_0(this int64) int64 {
	return MeteredGameObject__uget_minX(this)
	return 0
	return 0
}
func MeteredGameObject__m_setMinX_1__pO(this int64, p_minX int64) int64 {
	var l_minX int64 = p_minX
	_ = l_minX
	MeteredGameObject__uset_minX(this, l_minX)
	return 0
	return 0
}
func MeteredGameObject__m_getMaxX_0(this int64) int64 {
	return MeteredGameObject__uget_maxX(this)
	return 0
	return 0
}
func MeteredGameObject__m_setMaxX_1__pO(this int64, p_maxX int64) int64 {
	var l_maxX int64 = p_maxX
	_ = l_maxX
	MeteredGameObject__uset_maxX(this, l_maxX)
	return 0
	return 0
}
func MeteredGameObject__m_getY_0(this int64) int64 {
	return MeteredGameObject__uget_y(this)
	return 0
	return 0
}
func MeteredGameObject__m_setY_1__pO(this int64, p_y int64) int64 {
	var l_y int64 = p_y
	_ = l_y
	MeteredGameObject__uset_y(this, l_y)
	return 0
	return 0
}
func MeteredGameObject__m_getSize_0(this int64) int64 {
	return MeteredGameObject__uget_size(this)
	return 0
	return 0
}
func MeteredGameObject__m_setSize_1__pO(this int64, p_size int64) int64 {
	var l_size int64 = p_size
	_ = l_size
	MeteredGameObject__uset_size(this, l_size)
	return 0
	return 0
}
var jls_f2c3e0c677eb int64 = 0
var jls_b1ed2e1b9d44 int64 = 0
var jls_0f968dd3af7f int64 = 0

