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
// jclass OpenGLESImageProcessor extends Object
var OpenGLESImageProcessor__sinit int64 = 0
var OpenGLESImageProcessor__sv_instance int64 = 0
func OpenGLESImageProcessor__sget_instance() int64 {
	OpenGLESImageProcessor__clinit()
	return OpenGLESImageProcessor__sv_instance
	return 0
}
func OpenGLESImageProcessor__sset_instance(v int64) int64 {
	OpenGLESImageProcessor__clinit()
	OpenGLESImageProcessor__sv_instance = v
	return v
	return 0
}
func OpenGLESImageProcessor__clinit() int64 {
	if (OpenGLESImageProcessor__sinit != 0) {
		return 0
	}
	OpenGLESImageProcessor__sinit = 1
	Object__clinit()
	OpenGLESImageProcessor__sv_instance = OpenGLESImageProcessor__new_0()
	return 0
	return 0
}
func OpenGLESImageProcessor__initFields(this int64) int64 {
	return 0
	return 0
}
func OpenGLESImageProcessor__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return OpenGLESImageProcessor__initFields(this)
	return 0
}
func OpenGLESImageProcessor__new_0() int64 {
	OpenGLESImageProcessor__clinit()
	var this int64 = jnew(jcid_OpenGLESImageProcessor, jsize_OpenGLESImageProcessor)
	_ = this
	OpenGLESImageProcessor__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func OpenGLESImageProcessor__s_getInstance_0() int64 {
	OpenGLESImageProcessor__clinit()
	return OpenGLESImageProcessor__sget_instance()
	return 0
	return 0
}
func OpenGLESImageProcessor__m_translate_3__pODD(this int64, p_gl int64, p_translateX int64, p_translateY int64) int64 {
	var l_gl int64 = p_gl
	_ = l_gl
	var l_translateX int64 = p_translateX
	_ = l_translateX
	var l_translateY int64 = p_translateY
	_ = l_translateY
	jm_glTranslatef_3__hDDI(l_gl, l_translateX, l_translateY, 0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func OpenGLESImageProcessor__m_rotate_2__pOD(this int64, p_gl int64, p_angle int64) int64 {
	var l_gl int64 = p_gl
	_ = l_gl
	var l_angle int64 = p_angle
	_ = l_angle
	jm_glRotatef_4__hDIII(l_gl, jd((0.0 - jf(l_angle))), 0, 0, 1)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func OpenGLESImageProcessor__m_scale_3__pODD(this int64, p_gl int64, p_scaleX int64, p_scaleY int64) int64 {
	var l_gl int64 = p_gl
	_ = l_gl
	var l_scaleX int64 = p_scaleX
	_ = l_scaleX
	var l_scaleY int64 = p_scaleY
	_ = l_scaleY
	jm_glScalef_3__hDDI(l_gl, l_scaleX, l_scaleY, 1)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func OpenGLESImageProcessor__m_colorMask_5__pODDDD(this int64, p_gl int64, p_red int64, p_green int64, p_blue int64, p_alpha int64) int64 {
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
	return 0
	return 0
}

