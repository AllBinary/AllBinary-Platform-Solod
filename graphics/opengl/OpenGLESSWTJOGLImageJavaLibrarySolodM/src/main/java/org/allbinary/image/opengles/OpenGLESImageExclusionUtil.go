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
// jclass OpenGLESImageExclusionUtil extends Object
// jfield OpenGLESImageExclusionUtil EXCLUSION list
var OpenGLESImageExclusionUtil__sinit int64 = 0
var OpenGLESImageExclusionUtil__sv_instance int64 = 0
func OpenGLESImageExclusionUtil__sget_instance() int64 {
	OpenGLESImageExclusionUtil__clinit()
	return OpenGLESImageExclusionUtil__sv_instance
	return 0
}
func OpenGLESImageExclusionUtil__sset_instance(v int64) int64 {
	OpenGLESImageExclusionUtil__clinit()
	OpenGLESImageExclusionUtil__sv_instance = v
	return v
	return 0
}
func OpenGLESImageExclusionUtil__clinit() int64 {
	if (OpenGLESImageExclusionUtil__sinit != 0) {
		return 0
	}
	OpenGLESImageExclusionUtil__sinit = 1
	Object__clinit()
	OpenGLESImageExclusionUtil__sv_instance = OpenGLESImageExclusionUtil__new_0()
	return 0
	return 0
}
func OpenGLESImageExclusionUtil__initFields(this int64) int64 {
	OpenGLESImageExclusionUtil__uset_EXCLUSION(this, jr_literal(&jls_1df622aaec9d, "font"))
	if (jexc != 0) {
		return 0
	}
	OpenGLESImageExclusionUtil__uset_list(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func OpenGLESImageExclusionUtil__s_getInstance_0() int64 {
	OpenGLESImageExclusionUtil__clinit()
	return OpenGLESImageExclusionUtil__sget_instance()
	return 0
	return 0
}
func OpenGLESImageExclusionUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	OpenGLESImageExclusionUtil__initFields(this)
	return 0
	return 0
}
func OpenGLESImageExclusionUtil__new_0() int64 {
	OpenGLESImageExclusionUtil__clinit()
	var this int64 = jnew(jcid_OpenGLESImageExclusionUtil, jsize_OpenGLESImageExclusionUtil)
	_ = this
	OpenGLESImageExclusionUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func OpenGLESImageExclusionUtil__m_isCustomScaling_1__pO(this int64, p_image int64) int64 {
	var l_image int64 = p_image
	_ = l_image
	var l_imageName int64 = jm_getName_0(l_image)
	_ = l_imageName
	if (jexc != 0) {
		return 0
	}
	var l_isNormalScaling int64 = jb((jt(jb((jm_size_0(OpenGLESImageExclusionUtil__uget_list(this)) == 0))) || jt(jm_startsWith_1__hS(l_imageName, OpenGLESImageExclusionUtil__uget_EXCLUSION(this)))))
	_ = l_isNormalScaling
	if (jexc != 0) {
		return 0
	}
	if jt(l_isNormalScaling) {
		return 0
	} else {
		var l_size int64 = jm_size_0(OpenGLESImageExclusionUtil__uget_list(this))
		_ = l_size
		if (jexc != 0) {
			return 0
		}
		var l_name int64 = 0
		_ = l_name
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N70735 bool = true
			_ = jfirst_N70735
			for {
				if (!jfirst_N70735) {
					l_index = ji((l_index + 1))
				}
				jfirst_N70735 = false
				if (!jt(jb((l_index < l_size)))) {
					break
				}
				l_name = jm_get_1__hI(OpenGLESImageExclusionUtil__uget_list(this), l_index)
				if (jexc != 0) {
					break
				}
				if jt(jm_startsWith_1__hS(l_imageName, l_name)) {
					l_isNormalScaling = 1
				}
			}
		}
		if (jexc != 0) {
			return 0
		}
	}
	if jt(l_isNormalScaling) {
		return 0
	} else {
		return 1
	}
	return 0
	return 0
}
var jls_1df622aaec9d int64 = 0

