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
// jpackage org.allbinary.business.user.commerce.shipping
// jclass ShippingMethodsFactory extends Object
// jfield ShippingMethodsFactory defaultShippingMethodInterface document shippingVector
var ShippingMethodsFactory__sinit int64 = 0
var ShippingMethodsFactory__sv_SHIPPINGMETHODSFILEPATHSTRING int64 = 0
func ShippingMethodsFactory__sget_SHIPPINGMETHODSFILEPATHSTRING() int64 {
	ShippingMethodsFactory__clinit()
	return ShippingMethodsFactory__sv_SHIPPINGMETHODSFILEPATHSTRING
	return 0
}
func ShippingMethodsFactory__sset_SHIPPINGMETHODSFILEPATHSTRING(v int64) int64 {
	ShippingMethodsFactory__clinit()
	ShippingMethodsFactory__sv_SHIPPINGMETHODSFILEPATHSTRING = v
	return v
	return 0
}
var ShippingMethodsFactory__sv_SHIPPINGMETHODSFILENAME int64 = 0
func ShippingMethodsFactory__sget_SHIPPINGMETHODSFILENAME() int64 {
	ShippingMethodsFactory__clinit()
	return ShippingMethodsFactory__sv_SHIPPINGMETHODSFILENAME
	return 0
}
func ShippingMethodsFactory__sset_SHIPPINGMETHODSFILENAME(v int64) int64 {
	ShippingMethodsFactory__clinit()
	ShippingMethodsFactory__sv_SHIPPINGMETHODSFILENAME = v
	return v
	return 0
}
func ShippingMethodsFactory__clinit() int64 {
	if (ShippingMethodsFactory__sinit != 0) {
		return 0
	}
	ShippingMethodsFactory__sinit = 1
	Object__clinit()
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	var l_sep int64 = jgetf_SEPARATOR(AbPathData__s_getInstance_0())
	_ = l_sep
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_sep)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_af789b35c3fe, "generic"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_sep)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_1d4d14d0ab26, "shipping"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_sep)
	if (jexc != 0) {
		return 0
	}
	ShippingMethodsFactory__uset_SHIPPINGMETHODSFILEPATHSTRING(0, jm_toString_0(l_stringBuffer))
	if (jexc != 0) {
		return 0
	}
	ShippingMethodsFactory__sv_SHIPPINGMETHODSFILENAME = jr_literal(&jls_667f938d5e68, "shippingMethods.xml")
	return 0
	return 0
}
func ShippingMethodsFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func ShippingMethodsFactory__init_2(this int64, p_abeClientInformation int64, p_storeFrontInterface int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_storeFrontInterface int64 = p_storeFrontInterface
	_ = l_storeFrontInterface
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ShippingMethodsFactory__initFields(this)
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	var l_sep int64 = jgetf_SEPARATOR(AbPathData__s_getInstance_0())
	_ = l_sep
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, URLGLOBALS__s_getMainPath_0())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_XSLPATH(FREEBLISKET_PATH_GLOBALS__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_getName_0(l_storeFrontInterface))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_sep)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, ShippingMethodsFactory__sget_SHIPPINGMETHODSFILEPATHSTRING())
	if (jexc != 0) {
		return 0
	}
	var l_abPath int64 = AbPath__new_2(jm_toString_0(l_stringBuffer), ShippingMethodsFactory__uget_SHIPPINGMETHODSFILENAME(this))
	_ = l_abPath
	if (jexc != 0) {
		return 0
	}
	var l_data int64 = jm_get_1__hO(CryptFileReader__new_2(jgetf_UNCRYPTED_EXTENSION(TransformInfoObjectConfigData__s_getInstance_0()), jgetf_ENCRYPTED_EXTENSION(TransformInfoObjectConfigData__s_getInstance_0())), l_abPath)
	_ = l_data
	if (jexc != 0) {
		return 0
	}
	ShippingMethodsFactory__uset_document(this, DomDocumentHelper__s_create_1__hS(l_data))
	if (jexc != 0) {
		return 0
	}
	ShippingMethodsFactory__uset_shippingVector(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	var l_nodeList int64 = jm_getElementsByTagName_1__hS(ShippingMethodsFactory__uget_document(this), ShippingMethodsData__sget_NAME())
	_ = l_nodeList
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N72554 bool = true
		_ = jfirst_N72554
		for {
			if (!jfirst_N72554) {
				l_index = ji((l_index + 1))
			}
			jfirst_N72554 = false
			if (!jt(jb((l_index < jm_getLength_0(l_nodeList))))) {
				break
			}
			var l_node int64 = jm_item_1__hI(l_nodeList, l_index)
			_ = l_node
			if (jexc != 0) {
				break
			}
			var l_shippingMethodNodeChildren int64 = jm_getChildNodes_0(l_node)
			_ = l_shippingMethodNodeChildren
			if (jexc != 0) {
				break
			}
			var l_shippingMethodNameNode int64 = DomSearchHelper__s_getNode_2__hSO(ShippingMethodData__sget_NAME(), l_shippingMethodNodeChildren)
			_ = l_shippingMethodNameNode
			if (jexc != 0) {
				break
			}
			var l_classNameNode int64 = DomSearchHelper__s_getNode_2__hSU(DynamicObjectData__sget_NAME(), jm_getChildNodes_0(l_shippingMethodNameNode))
			_ = l_classNameNode
			if (jexc != 0) {
				break
			}
			var l_shippingMethodClassName int64 = DomNodeHelper__s_getTextNodeValue_1__hO(l_classNameNode)
			_ = l_shippingMethodClassName
			if (jexc != 0) {
				break
			}
			var l_shippingMethodInterface int64 = jm_getInstance_2__hOS(AbeFactory__s_getInstance_0(), l_abeClientInformation, l_shippingMethodClassName)
			_ = l_shippingMethodInterface
			if (jexc != 0) {
				break
			}
			jm_add_1__hO(ShippingMethodsFactory__uget_shippingVector(this), l_shippingMethodInterface)
			if (jexc != 0) {
				break
			}
			var l_defaultShippingMethodNameNode int64 = DomSearchHelper__s_getNode_2__hSU(ShippingMethodData__sget_DEFAULT(), jm_getChildNodes_0(l_shippingMethodNameNode))
			_ = l_defaultShippingMethodNameNode
			if (jexc != 0) {
				break
			}
			var l_defaultShippingMethodNameNodeValue int64 = DomNodeHelper__s_getTextNodeValue_1__hO(l_defaultShippingMethodNameNode)
			_ = l_defaultShippingMethodNameNodeValue
			if (jexc != 0) {
				break
			}
			if jt(jb((jt(jb((l_defaultShippingMethodNameNodeValue != 0))) && jt(jb((jm_compareTo_1__hS(l_defaultShippingMethodNameNodeValue, ShippingMethodData__sget_DEFAULT()) == 0)))))) {
				ShippingMethodsFactory__uset_defaultShippingMethodInterface(this, l_shippingMethodInterface)
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jm_size_0(ShippingMethodsFactory__uget_shippingVector(this)) < 1))) {
		ShippingMethodsFactory__uset_defaultShippingMethodInterface(this, BasicWeightShippingModuleView__new_0())
		if (jexc != 0) {
			return 0
		}
		jm_add_1__hO(ShippingMethodsFactory__uget_shippingVector(this), ShippingMethodsFactory__uget_defaultShippingMethodInterface(this))
		if (jexc != 0) {
			return 0
		}
		jm_add_1__hO(ShippingMethodsFactory__uget_shippingVector(this), NoShippingModuleView__new_0())
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func ShippingMethodsFactory__new_2(p_abeClientInformation int64, p_storeFrontInterface int64) int64 {
	ShippingMethodsFactory__clinit()
	var this int64 = jnew(jcid_ShippingMethodsFactory, jsize_ShippingMethodsFactory)
	_ = this
	ShippingMethodsFactory__init_2(this, p_abeClientInformation, p_storeFrontInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ShippingMethodsFactory__m_getInstance_0(this int64) int64 {
	return ShippingMethodsFactory__uget_shippingVector(this)
	return 0
	return 0
}
func ShippingMethodsFactory__m_getDefaultInstance_0(this int64) int64 {
	return ShippingMethodsFactory__uget_defaultShippingMethodInterface(this)
	return 0
	return 0
}
var jls_af789b35c3fe int64 = 0
var jls_1d4d14d0ab26 int64 = 0
var jls_667f938d5e68 int64 = 0

