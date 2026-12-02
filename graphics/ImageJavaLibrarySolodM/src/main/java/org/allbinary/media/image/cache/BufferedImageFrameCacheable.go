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
// jclass BufferedImageFrameCacheable extends Object implements CacheableInterface
// jfield BufferedImageFrameCacheable frame bufferedImage
var BufferedImageFrameCacheable__sinit int64 = 0
func BufferedImageFrameCacheable__clinit() int64 {
	if (BufferedImageFrameCacheable__sinit != 0) {
		return 0
	}
	BufferedImageFrameCacheable__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func BufferedImageFrameCacheable__initFields(this int64) int64 {
	return 0
	return 0
}
func BufferedImageFrameCacheable__init_2(this int64, p_bufferedImage int64, p_frame int64) int64 {
	var l_bufferedImage int64 = p_bufferedImage
	_ = l_bufferedImage
	var l_frame int64 = p_frame
	_ = l_frame
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BufferedImageFrameCacheable__initFields(this)
	BufferedImageFrameCacheable__uset_frame(this, l_frame)
	jm_setBufferedImage_1__hO(this, l_bufferedImage)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BufferedImageFrameCacheable__new_2(p_bufferedImage int64, p_frame int64) int64 {
	BufferedImageFrameCacheable__clinit()
	var this int64 = jnew(jcid_BufferedImageFrameCacheable, jsize_BufferedImageFrameCacheable)
	_ = this
	BufferedImageFrameCacheable__init_2(this, p_bufferedImage, p_frame)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BufferedImageFrameCacheable__m_getKey_0(this int64) int64 {
	return BufferedImageFrameCacheable__uget_frame(this)
	return 0
	return 0
}
func BufferedImageFrameCacheable__m_getBufferedImage_0(this int64) int64 {
	return BufferedImageFrameCacheable__uget_bufferedImage(this)
	return 0
	return 0
}
func BufferedImageFrameCacheable__m_setBufferedImage_1__pO(this int64, p_bufferedImage int64) int64 {
	var l_bufferedImage int64 = p_bufferedImage
	_ = l_bufferedImage
	BufferedImageFrameCacheable__uset_bufferedImage(this, l_bufferedImage)
	return 0
	return 0
}
func BufferedImageFrameCacheable__m_getFrame_0(this int64) int64 {
	return BufferedImageFrameCacheable__uget_frame(this)
	return 0
	return 0
}
func BufferedImageFrameCacheable__m_setFrame_1__pO(this int64, p_frame int64) int64 {
	var l_frame int64 = p_frame
	_ = l_frame
	BufferedImageFrameCacheable__uset_frame(this, l_frame)
	return 0
	return 0
}
func BufferedImageFrameCacheable__m_toString_0(this int64) int64 {
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_classNameOf(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_50e281106535, " Frame: "))
	if (jexc != 0) {
		return 0
	}
	jm_appendlong_1__hO(l_stringBuffer, jm_getFrame_0(this))
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
var jls_50e281106535 int64 = 0

