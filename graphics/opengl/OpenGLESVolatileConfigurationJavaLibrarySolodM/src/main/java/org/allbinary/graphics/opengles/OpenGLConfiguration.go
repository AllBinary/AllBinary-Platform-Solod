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
// jpackage org.allbinary.graphics.opengles
// jclass OpenGLConfiguration extends Object
// jfield OpenGLConfiguration logUtil commonStrings opengl type imageColor color versionSelector
var OpenGLConfiguration__sinit int64 = 0
var OpenGLConfiguration__sv_instance int64 = 0
func OpenGLConfiguration__sget_instance() int64 {
	OpenGLConfiguration__clinit()
	return OpenGLConfiguration__sv_instance
	return 0
}
func OpenGLConfiguration__sset_instance(v int64) int64 {
	OpenGLConfiguration__clinit()
	OpenGLConfiguration__sv_instance = v
	return v
	return 0
}
func OpenGLConfiguration__clinit() int64 {
	if (OpenGLConfiguration__sinit != 0) {
		return 0
	}
	OpenGLConfiguration__sinit = 1
	Object__clinit()
	OpenGLConfiguration__sv_instance = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
	return 0
	return 0
}
func OpenGLConfiguration__initFields(this int64) int64 {
	OpenGLConfiguration__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	OpenGLConfiguration__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	OpenGLConfiguration__uset_opengl(this, 0)
	if (jexc != 0) {
		return 0
	}
	OpenGLConfiguration__uset_type(this, jgetf_OPENGL_AS_GAME_THREAD(OpenGLFeatureFactory__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	OpenGLConfiguration__uset_imageColor(this, jgetf_IMAGE_COLOR_DEPTH_4444(OpenGLFeatureFactory__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	OpenGLConfiguration__uset_color(this, jgetf_IMAGE_COLOR_DEPTH_4444(OpenGLFeatureFactory__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	OpenGLConfiguration__uset_versionSelector(this, jgetf_OPENGL_AUTO_SELECT(OpenGLFeatureFactory__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func OpenGLConfiguration__s_getInstance_0() int64 {
	OpenGLConfiguration__clinit()
	if jt(jb((OpenGLConfiguration__sget_instance() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())))) {
		OpenGLConfiguration__sset_instance(OpenGLConfiguration__new_0())
		if (jexc != 0) {
			return 0
		}
	}
	return OpenGLConfiguration__sget_instance()
	return 0
	return 0
}
func OpenGLConfiguration__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	OpenGLConfiguration__initFields(this)
	return 0
	return 0
}
func OpenGLConfiguration__new_0() int64 {
	OpenGLConfiguration__clinit()
	var this int64 = jnew(jcid_OpenGLConfiguration, jsize_OpenGLConfiguration)
	_ = this
	OpenGLConfiguration__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func OpenGLConfiguration__m_write_0(this int64) int64 {
	return 0
	return 0
}
func OpenGLConfiguration__m_init_0(this int64) int64 {
	var l_features int64 = Features__s_getInstance_0()
	_ = l_features
	if (jexc != 0) {
		return 0
	}
	if jt(jm_isChangedFeature_1__hU(ChangedGameFeatureListener__s_getInstance_0(), jgetf_STATIC(MainFeatureFactory__s_getInstance_0()))) {
		if jt(jm_isOpenGL_0(this)) {
			if jt(jnot(jm_isDefault_1__hU(l_features, jgetf_OPENGL(OpenGLFeatureFactory__s_getInstance_0())))) {
				jm_putF_3__hSOS(OpenGLConfiguration__uget_logUtil(this), jr_literal(&jls_af5ad92b2093, "Turning on OpenGL"), this, jgetf_INIT(OpenGLConfiguration__uget_commonStrings(this)))
				if (jexc != 0) {
					return 0
				}
				jm_addDefault_1__hU(l_features, jgetf_OPENGL(OpenGLFeatureFactory__s_getInstance_0()))
				if (jexc != 0) {
					return 0
				}
				jm_putF_3__hSOS(OpenGLConfiguration__uget_logUtil(this), jr_concat(jr_literal(&jls_3ef6440cf892, "Using OpenGL Type Feature: "), jr_strOf(jm_getType_0(this))), this, jgetf_INIT(OpenGLConfiguration__uget_commonStrings(this)))
				if (jexc != 0) {
					return 0
				}
				jm_addDefault_1__hO(l_features, jm_getType_0(this))
				if (jexc != 0) {
					return 0
				}
				jm_putF_3__hSOS(OpenGLConfiguration__uget_logUtil(this), jr_concat(jr_literal(&jls_7a4bbc3ee271, "Using OpenGL ImageColor Feature: "), jr_strOf(jm_getImageColor_0(this))), this, jgetf_INIT(OpenGLConfiguration__uget_commonStrings(this)))
				if (jexc != 0) {
					return 0
				}
				jm_addDefault_1__hO(l_features, jm_getImageColor_0(this))
				if (jexc != 0) {
					return 0
				}
				jm_putF_3__hSOS(OpenGLConfiguration__uget_logUtil(this), jr_concat(jr_literal(&jls_9e7d7e834113, "Using OpenGL Color Feature: "), jr_strOf(jm_getColor_0(this))), this, jgetf_INIT(OpenGLConfiguration__uget_commonStrings(this)))
				if (jexc != 0) {
					return 0
				}
				jm_addDefault_1__hO(l_features, jm_getColor_0(this))
				if (jexc != 0) {
					return 0
				}
				jm_putF_3__hSOS(OpenGLConfiguration__uget_logUtil(this), jr_concat(jr_literal(&jls_868bad785278, "Using OpenGL Version Selector Feature: "), jr_strOf(jm_getVersionSelector_0(this))), this, jgetf_INIT(OpenGLConfiguration__uget_commonStrings(this)))
				if (jexc != 0) {
					return 0
				}
				jm_addDefault_1__hO(l_features, jm_getVersionSelector_0(this))
				if (jexc != 0) {
					return 0
				}
			}
		} else {
			jm_putF_3__hSOS(OpenGLConfiguration__uget_logUtil(this), jr_literal(&jls_8d0601e5a8a7, "OpenGL is Off"), this, jgetf_INIT(OpenGLConfiguration__uget_commonStrings(this)))
			if (jexc != 0) {
				return 0
			}
		}
	} else {
		if jt(jb((jt(jm_isOpenGL_0(this)) && jt(jnot(jm_isDefault_1__hU(l_features, jgetf_OPENGL(OpenGLFeatureFactory__s_getInstance_0()))))))) {
			PreLogUtil__s_put_3__hSOS(jr_literal(&jls_127c2bf5a5ea, "OpenGL is set but not Enabled since Statics where not cleared (Reboot or Complete exit is Required)"), this, jgetf_INIT(OpenGLConfiguration__uget_commonStrings(this)))
			if (jexc != 0) {
				return 0
			}
		}
	}
	PreLogUtil__s_put_3__hSOS(jm_toString_0(this), this, jgetf_INIT(OpenGLConfiguration__uget_commonStrings(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func OpenGLConfiguration__m_update_2__pOZ(this int64, p_gameFeature int64, p_colorLocked int64) int64 {
	var l_gameFeature int64 = p_gameFeature
	_ = l_gameFeature
	var l_colorLocked int64 = p_colorLocked
	_ = l_colorLocked
	var l_features int64 = Features__s_getInstance_0()
	_ = l_features
	if (jexc != 0) {
		return 0
	}
	var l_openGLFeatureFactory int64 = OpenGLFeatureFactory__s_getInstance_0()
	_ = l_openGLFeatureFactory
	if (jexc != 0) {
		return 0
	}
	var l_modified int64 = 0
	_ = l_modified
	if jt(jb((l_gameFeature == jgetf_OPENGL(l_openGLFeatureFactory)))) {
		if jt(jm_isFeature_1__hO(l_features, l_gameFeature)) {
			if jt(jnot(jm_isOpenGL_0(this))) {
				jm_setOpenGL_1__hZ(this, 1)
				if (jexc != 0) {
					return 0
				}
				l_modified = 1
			}
		} else {
			if jt(jm_isOpenGL_0(this)) {
				jm_setOpenGL_1__hZ(this, 0)
				if (jexc != 0) {
					return 0
				}
				l_modified = 1
			}
		}
	}
	if jt(jb((jt(jb((l_gameFeature == jgetf_OPENGL_AND_GAME_HAVE_DIFFERENT_THREADS(l_openGLFeatureFactory)))) || jt(jb((l_gameFeature == jgetf_OPENGL_AS_GAME_THREAD(l_openGLFeatureFactory))))))) {
		if jt(jm_isFeature_1__hO(l_features, l_gameFeature)) {
			if jt(jb((l_gameFeature != jm_getType_0(this)))) {
				jm_setType_1__hO(this, l_gameFeature)
				if (jexc != 0) {
					return 0
				}
				l_modified = 1
			}
		}
	}
	if jt(jb((jt(jb((jt(jb((l_gameFeature == jgetf_IMAGE_COLOR_DEPTH_4444(l_openGLFeatureFactory)))) || jt(jb((l_gameFeature == jgetf_IMAGE_COLOR_DEPTH_565(l_openGLFeatureFactory))))))) || jt(jb((l_gameFeature == jgetf_IMAGE_COLOR_DEPTH_8888(l_openGLFeatureFactory))))))) {
		if jt(jm_isFeature_1__hO(l_features, l_gameFeature)) {
			if jt(jb((jm_getImageColor_0(this) != l_gameFeature))) {
				jm_setImageColor_1__hO(this, l_gameFeature)
				if (jexc != 0) {
					return 0
				}
				if jt(l_colorLocked) {
					if jt(jb((l_gameFeature == jgetf_IMAGE_COLOR_DEPTH_4444(l_openGLFeatureFactory)))) {
						jm_setColor_1__hU(this, jgetf_OPENGL_COLOR_DEPTH_4444(l_openGLFeatureFactory))
						if (jexc != 0) {
							return 0
						}
					} else if jt(jb((l_gameFeature == jgetf_IMAGE_COLOR_DEPTH_565(l_openGLFeatureFactory)))) {
						jm_setColor_1__hU(this, jgetf_OPENGL_COLOR_DEPTH_565(l_openGLFeatureFactory))
						if (jexc != 0) {
							return 0
						}
					} else if jt(jb((l_gameFeature == jgetf_IMAGE_COLOR_DEPTH_8888(l_openGLFeatureFactory)))) {
						jm_setColor_1__hU(this, jgetf_OPENGL_COLOR_DEPTH_8888(l_openGLFeatureFactory))
						if (jexc != 0) {
							return 0
						}
					}
				}
				l_modified = 1
			}
		}
	}
	if jt(jb((jt(jb((jt(jb((l_gameFeature == jgetf_OPENGL_COLOR_DEPTH_4444(l_openGLFeatureFactory)))) || jt(jb((l_gameFeature == jgetf_OPENGL_COLOR_DEPTH_565(l_openGLFeatureFactory))))))) || jt(jb((l_gameFeature == jgetf_OPENGL_COLOR_DEPTH_8888(l_openGLFeatureFactory))))))) {
		if jt(jm_isFeature_1__hO(l_features, l_gameFeature)) {
			if jt(jb((jm_getColor_0(this) != l_gameFeature))) {
				jm_setColor_1__hO(this, l_gameFeature)
				if (jexc != 0) {
					return 0
				}
				l_modified = 1
			}
		}
	}
	if jt(jb((jt(jb((l_gameFeature == jgetf_OPENGL_AUTO_SELECT(l_openGLFeatureFactory)))) || jt(jb((l_gameFeature == jgetf_OPENGL_MINIMUM(l_openGLFeatureFactory))))))) {
		if jt(jm_isFeature_1__hO(l_features, l_gameFeature)) {
			jm_setVersionSelector_1__hO(this, l_gameFeature)
			if (jexc != 0) {
				return 0
			}
		}
		l_modified = 1
	}
	return 0
	return 0
}
func OpenGLConfiguration__m_setOpenGL_1__pZ(this int64, p_opengl int64) int64 {
	var l_opengl int64 = p_opengl
	_ = l_opengl
	OpenGLConfiguration__uset_opengl(this, l_opengl)
	return 0
	return 0
}
func OpenGLConfiguration__m_isOpenGL_0(this int64) int64 {
	return OpenGLConfiguration__uget_opengl(this)
	return 0
	return 0
}
func OpenGLConfiguration__m_setImageColor_1__pO(this int64, p_imageColor int64) int64 {
	var l_imageColor int64 = p_imageColor
	_ = l_imageColor
	OpenGLConfiguration__uset_imageColor(this, l_imageColor)
	return 0
	return 0
}
func OpenGLConfiguration__m_getImageColor_0(this int64) int64 {
	return OpenGLConfiguration__uget_imageColor(this)
	return 0
	return 0
}
func OpenGLConfiguration__m_setColor_1__pO(this int64, p_color int64) int64 {
	var l_color int64 = p_color
	_ = l_color
	OpenGLConfiguration__uset_color(this, l_color)
	return 0
	return 0
}
func OpenGLConfiguration__m_getColor_0(this int64) int64 {
	return OpenGLConfiguration__uget_color(this)
	return 0
	return 0
}
func OpenGLConfiguration__m_setVersionSelector_1__pO(this int64, p_versionSelector int64) int64 {
	var l_versionSelector int64 = p_versionSelector
	_ = l_versionSelector
	OpenGLConfiguration__uset_versionSelector(this, l_versionSelector)
	return 0
	return 0
}
func OpenGLConfiguration__m_getVersionSelector_0(this int64) int64 {
	return OpenGLConfiguration__uget_versionSelector(this)
	return 0
	return 0
}
func OpenGLConfiguration__m_setType_1__pO(this int64, p_type int64) int64 {
	var l_type int64 = p_type
	_ = l_type
	OpenGLConfiguration__uset_type(this, l_type)
	return 0
	return 0
}
func OpenGLConfiguration__m_getType_0(this int64) int64 {
	return OpenGLConfiguration__uget_type(this)
	return 0
	return 0
}
func OpenGLConfiguration__m_toString_0(this int64) int64 {
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	var l_stringUtil int64 = StringUtil__s_getInstance_0()
	_ = l_stringUtil
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_1f6a9be2ad07, " isOpenGL: "))
	if (jexc != 0) {
		return 0
	}
	jm_appendboolean_1__hZ(l_stringBuffer, jm_isOpenGL_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_08ebedc7bfb2, " VersionSelector: "))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_1__hO(l_stringUtil, jm_getVersionSelector_0(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_5f9af21e682a, " Type: "))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_1__hO(l_stringUtil, jm_getType_0(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_0331da846c13, " Image Color: "))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_1__hO(l_stringUtil, jm_getImageColor_0(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_88b0bfe14c57, " Color: "))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_1__hO(l_stringUtil, jm_getColor_0(this)))
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
var jls_af5ad92b2093 int64 = 0
var jls_3ef6440cf892 int64 = 0
var jls_7a4bbc3ee271 int64 = 0
var jls_9e7d7e834113 int64 = 0
var jls_868bad785278 int64 = 0
var jls_8d0601e5a8a7 int64 = 0
var jls_127c2bf5a5ea int64 = 0
var jls_1f6a9be2ad07 int64 = 0
var jls_08ebedc7bfb2 int64 = 0
var jls_5f9af21e682a int64 = 0
var jls_0331da846c13 int64 = 0
var jls_88b0bfe14c57 int64 = 0

