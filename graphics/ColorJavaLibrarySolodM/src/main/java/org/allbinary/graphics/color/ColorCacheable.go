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
// jpackage org.allbinary.graphics.color
// jclass ColorCacheable extends Object implements CacheableInterface
// jfield ColorCacheable key color
var ColorCacheable__sinit int64 = 0
func ColorCacheable__clinit() int64 {
	if (ColorCacheable__sinit != 0) {
		return 0
	}
	ColorCacheable__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func ColorCacheable__initFields(this int64) int64 {
	return 0
	return 0
}
func ColorCacheable__init_1(this int64, p_key int64) int64 {
	var l_key int64 = p_key
	_ = l_key
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ColorCacheable__initFields(this)
	ColorCacheable__uset_key(this, l_key)
	ColorCacheable__uset_color(this, Color__new_1(jm_intValue_0((l_key))))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ColorCacheable__new_1(p_key int64) int64 {
	ColorCacheable__clinit()
	var this int64 = jnew(jcid_ColorCacheable, jsize_ColorCacheable)
	_ = this
	ColorCacheable__init_1(this, p_key)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ColorCacheable__m_getKey_0(this int64) int64 {
	return ColorCacheable__uget_key(this)
	return 0
	return 0
}
func ColorCacheable__m_getColor_0(this int64) int64 {
	return ColorCacheable__uget_color(this)
	return 0
	return 0
}
func ColorCacheable__m_setColor_1__pO(this int64, p_color int64) int64 {
	var l_color int64 = p_color
	_ = l_color
	ColorCacheable__uset_color(this, l_color)
	return 0
	return 0
}

