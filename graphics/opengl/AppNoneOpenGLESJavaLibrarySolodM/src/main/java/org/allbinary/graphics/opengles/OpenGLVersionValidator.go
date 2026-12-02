//
// * 
// * AllBinary Open License Version 1 
// * Copyright (c) 2025 AllBinary 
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
// jpackage org.allbinary.graphics.opengles
// jclass OpenGLVersionValidator extends Object
// jfield OpenGLVersionValidator EGL_CONTEXT_CLIENT_VERSION_VALUE
var OpenGLVersionValidator__sinit int64 = 0
var OpenGLVersionValidator__sv_instance int64 = 0
func OpenGLVersionValidator__sget_instance() int64 {
	OpenGLVersionValidator__clinit()
	return OpenGLVersionValidator__sv_instance
	return 0
}
func OpenGLVersionValidator__sset_instance(v int64) int64 {
	OpenGLVersionValidator__clinit()
	OpenGLVersionValidator__sv_instance = v
	return v
	return 0
}
func OpenGLVersionValidator__clinit() int64 {
	if (OpenGLVersionValidator__sinit != 0) {
		return 0
	}
	OpenGLVersionValidator__sinit = 1
	Object__clinit()
	OpenGLVersionValidator__sv_instance = OpenGLVersionValidator__new_0()
	return 0
	return 0
}
func OpenGLVersionValidator__initFields(this int64) int64 {
	OpenGLVersionValidator__uset_EGL_CONTEXT_CLIENT_VERSION_VALUE(this, ((-1)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func OpenGLVersionValidator__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return OpenGLVersionValidator__initFields(this)
	return 0
}
func OpenGLVersionValidator__new_0() int64 {
	OpenGLVersionValidator__clinit()
	var this int64 = jnew(jcid_OpenGLVersionValidator, jsize_OpenGLVersionValidator)
	_ = this
	OpenGLVersionValidator__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func OpenGLVersionValidator__s_getInstance_0() int64 {
	OpenGLVersionValidator__clinit()
	return OpenGLVersionValidator__sget_instance()
	return 0
	return 0
}
func OpenGLVersionValidator__m_isGL31OrHigher_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func OpenGLVersionValidator__m_isAvailable_1__pS(this int64, p_glVersionRequired int64) int64 {
	var l_glVersionRequired int64 = p_glVersionRequired
	_ = l_glVersionRequired
	return 0
	return 0
	return 0
}
func OpenGLVersionValidator__m_setShaderComposite_2__pOO(this int64, p_shaderComposite int64, p_anyType int64) int64 {
	var l_shaderComposite int64 = p_shaderComposite
	_ = l_shaderComposite
	var l_anyType int64 = p_anyType
	_ = l_anyType
	return 0
	return 0
}

