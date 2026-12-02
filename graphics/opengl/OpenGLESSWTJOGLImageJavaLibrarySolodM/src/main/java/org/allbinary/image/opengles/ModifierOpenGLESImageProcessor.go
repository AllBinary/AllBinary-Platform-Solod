//
// * 
// * AllBinary Open License Version 1 
// * Copyright (c) 2022 AllBinary 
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
// jpackage org.allbinary.image.opengles
// jclass ModifierOpenGLESImageProcessor extends OpenGLESImageProcessor
var ModifierOpenGLESImageProcessor__sinit int64 = 0
var ModifierOpenGLESImageProcessor__sv_instanceC int64 = 0
func ModifierOpenGLESImageProcessor__sget_instanceC() int64 {
	ModifierOpenGLESImageProcessor__clinit()
	return ModifierOpenGLESImageProcessor__sv_instanceC
	return 0
}
func ModifierOpenGLESImageProcessor__sset_instanceC(v int64) int64 {
	ModifierOpenGLESImageProcessor__clinit()
	ModifierOpenGLESImageProcessor__sv_instanceC = v
	return v
	return 0
}
func ModifierOpenGLESImageProcessor__clinit() int64 {
	if (ModifierOpenGLESImageProcessor__sinit != 0) {
		return 0
	}
	ModifierOpenGLESImageProcessor__sinit = 1
	OpenGLESImageProcessor__clinit()
	ModifierOpenGLESImageProcessor__sv_instanceC = ModifierOpenGLESImageProcessor__new_0()
	return 0
	return 0
}
func ModifierOpenGLESImageProcessor__initFields(this int64) int64 {
	return 0
	return 0
}
func ModifierOpenGLESImageProcessor__init_0(this int64) int64 {
	OpenGLESImageProcessor__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return ModifierOpenGLESImageProcessor__initFields(this)
	return 0
}
func ModifierOpenGLESImageProcessor__new_0() int64 {
	ModifierOpenGLESImageProcessor__clinit()
	var this int64 = jnew(jcid_ModifierOpenGLESImageProcessor, jsize_ModifierOpenGLESImageProcessor)
	_ = this
	ModifierOpenGLESImageProcessor__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ModifierOpenGLESImageProcessor__s_getInstance_0() int64 {
	ModifierOpenGLESImageProcessor__clinit()
	return ModifierOpenGLESImageProcessor__sget_instanceC()
	return 0
	return 0
}
func ModifierOpenGLESImageProcessor__m_colorMask_5__pODDDD(this int64, p_gl int64, p_red int64, p_green int64, p_blue int64, p_alpha int64) int64 {
	var l_gl int64 = p_gl
	_ = l_gl
	var l_red int64 = p_red
	_ = l_red
	var l_green int64 = p_green
	_ = l_green
	var l_blue int64 = p_blue
	_ = l_blue
	var l_alpha int64 = p_alpha
	_ = l_alpha
	jm_glColor4f_4__hDDDD(l_gl, l_red, l_green, l_blue, l_alpha)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}

