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
// jpackage org.allbinary.media.image.cache
// jclass BufferedImageInfo extends Object
// jfield BufferedImageInfo width height type
var BufferedImageInfo__sinit int64 = 0
func BufferedImageInfo__clinit() int64 {
	if (BufferedImageInfo__sinit != 0) {
		return 0
	}
	BufferedImageInfo__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func BufferedImageInfo__initFields(this int64) int64 {
	return 0
	return 0
}
func BufferedImageInfo__init_3(this int64, p_width int64, p_height int64, p_type int64) int64 {
	var l_width int64 = p_width
	_ = l_width
	var l_height int64 = p_height
	_ = l_height
	var l_type int64 = p_type
	_ = l_type
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BufferedImageInfo__initFields(this)
	BufferedImageInfo__uset_width(this, l_width)
	BufferedImageInfo__uset_height(this, l_height)
	BufferedImageInfo__uset_type(this, l_type)
	return 0
	return 0
}
func BufferedImageInfo__new_3(p_width int64, p_height int64, p_type int64) int64 {
	BufferedImageInfo__clinit()
	var this int64 = jnew(jcid_BufferedImageInfo, jsize_BufferedImageInfo)
	_ = this
	BufferedImageInfo__init_3(this, p_width, p_height, p_type)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BufferedImageInfo__m_getWidth_0(this int64) int64 {
	return BufferedImageInfo__uget_width(this)
	return 0
	return 0
}
func BufferedImageInfo__m_setWidth_1__pI(this int64, p_width int64) int64 {
	var l_width int64 = p_width
	_ = l_width
	BufferedImageInfo__uset_width(this, l_width)
	return 0
	return 0
}
func BufferedImageInfo__m_getHeight_0(this int64) int64 {
	return BufferedImageInfo__uget_height(this)
	return 0
	return 0
}
func BufferedImageInfo__m_setHeight_1__pI(this int64, p_height int64) int64 {
	var l_height int64 = p_height
	_ = l_height
	BufferedImageInfo__uset_height(this, l_height)
	return 0
	return 0
}
func BufferedImageInfo__m_getType_0(this int64) int64 {
	return BufferedImageInfo__uget_type(this)
	return 0
	return 0
}
func BufferedImageInfo__m_setType_1__pI(this int64, p_type int64) int64 {
	var l_type int64 = p_type
	_ = l_type
	BufferedImageInfo__uset_type(this, l_type)
	return 0
	return 0
}
func BufferedImageInfo__m_toString_0(this int64) int64 {
	var l_commonLabels int64 = CommonLabels__s_getInstance_0()
	_ = l_commonLabels
	if (jexc != 0) {
		return 0
	}
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_1ffa7f09b7c5, "BufferedImageInfo -"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_WIDTH_LABEL(l_commonLabels))
	if (jexc != 0) {
		return 0
	}
	jm_appendint_1__hI(l_stringBuffer, jm_getWidth_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_HEIGHT_LABEL(l_commonLabels))
	if (jexc != 0) {
		return 0
	}
	jm_appendint_1__hI(l_stringBuffer, jm_getHeight_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_5f9af21e682a, " Type: "))
	if (jexc != 0) {
		return 0
	}
	jm_appendint_1__hI(l_stringBuffer, jm_getType_0(this))
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
var jls_1ffa7f09b7c5 int64 = 0
var jls_5f9af21e682a int64 = 0

