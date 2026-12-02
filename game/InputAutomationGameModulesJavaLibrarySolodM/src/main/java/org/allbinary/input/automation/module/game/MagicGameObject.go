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
// jclass MagicGameObject extends MeteredGameObject implements MagicGameObjectInterface
// jfield MagicGameObject MP_LABEL
var MagicGameObject__sinit int64 = 0
func MagicGameObject__clinit() int64 {
	if (MagicGameObject__sinit != 0) {
		return 0
	}
	MagicGameObject__sinit = 1
	MeteredGameObject__clinit()
	return 0
	return 0
}
func MagicGameObject__initFields(this int64) int64 {
	MagicGameObject__uset_MP_LABEL(this, jr_literal(&jls_e63081c761c7, "MP:"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MagicGameObject__init_4(this int64, p_bufferedImage int64, p_minX int64, p_maxX int64, p_y int64) int64 {
	var l_bufferedImage int64 = p_bufferedImage
	_ = l_bufferedImage
	var l_minX int64 = p_minX
	_ = l_minX
	var l_maxX int64 = p_maxX
	_ = l_maxX
	var l_y int64 = p_y
	_ = l_y
	MeteredGameObject__init_4(this, l_bufferedImage, l_minX, l_maxX, l_y)
	if (jexc != 0) {
		return 0
	}
	MagicGameObject__initFields(this)
	return 0
	return 0
}
func MagicGameObject__new_4(p_bufferedImage int64, p_minX int64, p_maxX int64, p_y int64) int64 {
	MagicGameObject__clinit()
	var this int64 = jnew(jcid_MagicGameObject, jsize_MagicGameObject)
	_ = this
	MagicGameObject__init_4(this, p_bufferedImage, p_minX, p_maxX, p_y)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MagicGameObject__m_toString_0(this int64) int64 {
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_NEW_LINE(CommonSeps__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, MagicGameObject__uget_MP_LABEL(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, MeteredGameObject__m_toString_0(this))
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
var jls_e63081c761c7 int64 = 0

