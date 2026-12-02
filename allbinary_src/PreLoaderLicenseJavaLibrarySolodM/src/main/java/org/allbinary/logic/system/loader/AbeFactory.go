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
// jpackage org.allbinary.logic.system.loader
// jclass AbeFactory extends Object
// jfield AbeFactory logUtil useCustomLoader
var AbeFactory__sinit int64 = 0
var AbeFactory__sv_instance int64 = 0
func AbeFactory__sget_instance() int64 {
	AbeFactory__clinit()
	return AbeFactory__sv_instance
	return 0
}
func AbeFactory__sset_instance(v int64) int64 {
	AbeFactory__clinit()
	AbeFactory__sv_instance = v
	return v
	return 0
}
func AbeFactory__clinit() int64 {
	if (AbeFactory__sinit != 0) {
		return 0
	}
	AbeFactory__sinit = 1
	Object__clinit()
	AbeFactory__sv_instance = AbeFactory__new_0()
	return 0
	return 0
}
func AbeFactory__initFields(this int64) int64 {
	AbeFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	AbeFactory__uset_useCustomLoader(this, 0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AbeFactory__s_getInstance_0() int64 {
	AbeFactory__clinit()
	return AbeFactory__sget_instance()
	return 0
	return 0
}
func AbeFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AbeFactory__initFields(this)
	return 0
	return 0
}
func AbeFactory__new_0() int64 {
	AbeFactory__clinit()
	var this int64 = jnew(jcid_AbeFactory, jsize_AbeFactory)
	_ = this
	AbeFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AbeFactory__m_getInstance_2__pOS(this int64, p_abeClientInformation int64, p_className int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_className int64 = p_className
	_ = l_className
	for {
		return jm_newInstance_0(jm_getClass_2__hOS(this, l_abeClientInformation, l_className))
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_LOADERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AbeFactory__uget_logUtil(this), jr_concat(jr_literal(&jls_0ef4f0fb9023, "Failure for: "), l_className), this, jr_literal(&jls_6131c7ae7b5d, "getInstance(classname)"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_LOADERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AbeFactory__uget_logUtil(this), jr_concat(jr_literal(&jls_0ef4f0fb9023, "Failure for: "), l_className), this, jr_literal(&jls_6131c7ae7b5d, "getInstance(classname)"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AbeFactory__m_getInstance_4__pOSAA(this int64, p_abeClientInformation int64, p_className int64, p_classes int64, p_params int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_className int64 = p_className
	_ = l_className
	var l_classes int64 = p_classes
	_ = l_classes
	var l_params int64 = p_params
	_ = l_params
	var l_constructor int64 = 0
	_ = l_constructor
	for {
		var l_parent int64 = WebappClassLoaderInfo__s_getLoader_0()
		_ = l_parent
		if (jexc != 0) {
			break
		}
		if jt(AbeFactory__uget_useCustomLoader(this)) {
			var l_loader int64 = AbeClassLoader__new_2(l_parent, jm_getKey_2__hOS(AbKeys__s_getInstance_0(), l_abeClientInformation, l_className))
			_ = l_loader
			if (jexc != 0) {
				break
			}
			var l_myClass int64 = jm_loadClass_1__hS(l_loader, l_className)
			_ = l_myClass
			if (jexc != 0) {
				break
			}
			l_constructor = jm_getConstructor_1__hA(l_myClass, l_classes)
			if (jexc != 0) {
				break
			}
			return jm_newInstance_1__hA(l_constructor, l_params)
		} else {
			var l_myClass int64 = jm_loadClass_1__hS(l_parent, l_className)
			_ = l_myClass
			if (jexc != 0) {
				break
			}
			l_constructor = jm_getConstructor_1__hA(l_myClass, l_classes)
			if (jexc != 0) {
				break
			}
			return jm_newInstance_1__hA(l_constructor, l_params)
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_LOADERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_0ef4f0fb9023, "Failure for: "))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, l_className)
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jgetf_SPACE(CommonSeps__s_getInstance_0()))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, ConstructorUtil__s_view_2__hOS(l_constructor, jgetf_NEW_LINE(CommonSeps__s_getInstance_0())))
			if (jexc != 0) {
				return 0
			}
			jm_put_4__hSOSU(AbeFactory__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_7209161fc1e4, "getInstance(className,params)"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_LOADERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_0ef4f0fb9023, "Failure for: "))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, l_className)
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jgetf_SPACE(CommonSeps__s_getInstance_0()))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, ConstructorUtil__s_view_2__hOS(l_constructor, jgetf_NEW_LINE(CommonSeps__s_getInstance_0())))
			if (jexc != 0) {
				return 0
			}
			jm_put_4__hSOSU(AbeFactory__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_7209161fc1e4, "getInstance(className,params)"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AbeFactory__m_getClass_2__pOS(this int64, p_abeClientInformation int64, p_className int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_className int64 = p_className
	_ = l_className
	for {
		var l_parent int64 = WebappClassLoaderInfo__s_getLoader_0()
		_ = l_parent
		if (jexc != 0) {
			break
		}
		if jt(AbeFactory__uget_useCustomLoader(this)) {
			var l_loader int64 = AbeClassLoader__new_2(l_parent, jm_getKey_2__hOS(AbKeys__s_getInstance_0(), l_abeClientInformation, l_className))
			_ = l_loader
			if (jexc != 0) {
				break
			}
			var l_c int64 = jm_loadClass_1__hS(l_loader, l_className)
			_ = l_c
			if (jexc != 0) {
				break
			}
			return l_c
		} else {
			var l_c int64 = jm_loadClass_1__hS(l_parent, l_className)
			_ = l_c
			if (jexc != 0) {
				break
			}
			return l_c
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_LOADERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AbeFactory__uget_logUtil(this), jr_concat(jr_literal(&jls_0ef4f0fb9023, "Failure for: "), l_className), this, jr_literal(&jls_3d895ea6b35f, "getClass(className)"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_LOADERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AbeFactory__uget_logUtil(this), jr_concat(jr_literal(&jls_0ef4f0fb9023, "Failure for: "), l_className), this, jr_literal(&jls_3d895ea6b35f, "getClass(className)"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_0ef4f0fb9023 int64 = 0
var jls_6131c7ae7b5d int64 = 0
var jls_7209161fc1e4 int64 = 0
var jls_3d895ea6b35f int64 = 0

