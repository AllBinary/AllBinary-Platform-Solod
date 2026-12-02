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
// jpackage org.allbinary.media.image.io
// jclass IIOImageCacheable extends Object implements CacheableInterface
// jfield IIOImageCacheable key iioImage
var IIOImageCacheable__sinit int64 = 0
func IIOImageCacheable__clinit() int64 {
	if (IIOImageCacheable__sinit != 0) {
		return 0
	}
	IIOImageCacheable__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func IIOImageCacheable__initFields(this int64) int64 {
	return 0
	return 0
}
func IIOImageCacheable__init_1(this int64, p_key int64) int64 {
	var l_key int64 = p_key
	_ = l_key
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	IIOImageCacheable__initFields(this)
	IIOImageCacheable__uset_key(this, l_key)
	return 0
	return 0
}
func IIOImageCacheable__new_1(p_key int64) int64 {
	IIOImageCacheable__clinit()
	var this int64 = jnew(jcid_IIOImageCacheable, jsize_IIOImageCacheable)
	_ = this
	IIOImageCacheable__init_1(this, p_key)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func IIOImageCacheable__m_getKey_0(this int64) int64 {
	return IIOImageCacheable__uget_key(this)
	return 0
	return 0
}
func IIOImageCacheable__m_setBufferedImage_1__pO(this int64, p_bufferedImage int64) int64 {
	var l_bufferedImage int64 = p_bufferedImage
	_ = l_bufferedImage
	jm_setIioImage_1__hO(this, IIOImage__new_3(l_bufferedImage, 0, 0))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func IIOImageCacheable__m_getIioImage_0(this int64) int64 {
	return IIOImageCacheable__uget_iioImage(this)
	return 0
	return 0
}
func IIOImageCacheable__m_setIioImage_1__pO(this int64, p_iioImage int64) int64 {
	var l_iioImage int64 = p_iioImage
	_ = l_iioImage
	IIOImageCacheable__uset_iioImage(this, l_iioImage)
	return 0
	return 0
}
func IIOImageCacheable__m_toString_0(this int64) int64 {
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_classNameOf(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_f321af1597c9, " Reusable IIOImage"))
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
var jls_f321af1597c9 int64 = 0

