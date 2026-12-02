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
// jpackage org.allbinary.business.user.commerce.money.tax
// jclass TaxFactory extends Object
// jfield TaxFactory logUtil commonStrings TAXATIONFILENAME
var TaxFactory__sinit int64 = 0
var TaxFactory__sv_instance int64 = 0
func TaxFactory__sget_instance() int64 {
	TaxFactory__clinit()
	return TaxFactory__sv_instance
	return 0
}
func TaxFactory__sset_instance(v int64) int64 {
	TaxFactory__clinit()
	TaxFactory__sv_instance = v
	return v
	return 0
}
func TaxFactory__clinit() int64 {
	if (TaxFactory__sinit != 0) {
		return 0
	}
	TaxFactory__sinit = 1
	Object__clinit()
	TaxFactory__sv_instance = TaxFactory__new_0()
	return 0
	return 0
}
func TaxFactory__initFields(this int64) int64 {
	TaxFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	TaxFactory__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	TaxFactory__uset_TAXATIONFILENAME(this, jr_literal(&jls_55f76e4411ea, "taxationMethod.xml"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TaxFactory__s_getInstance_0() int64 {
	TaxFactory__clinit()
	return TaxFactory__sget_instance()
	return 0
	return 0
}
func TaxFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TaxFactory__initFields(this)
	return 0
	return 0
}
func TaxFactory__new_0() int64 {
	TaxFactory__clinit()
	var this int64 = jnew(jcid_TaxFactory, jsize_TaxFactory)
	_ = this
	TaxFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TaxFactory__m_getInstance_2__pOO(this int64, p_abeClientInformation int64, p_storeFrontInterface int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_storeFrontInterface int64 = p_storeFrontInterface
	_ = l_storeFrontInterface
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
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
	jm_append_1__hS(l_stringBuffer, jgetf_SEPARATOR(AbPathData__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_af789b35c3fe, "generic"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_SEPARATOR(AbPathData__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c5e4182c4714, "taxes"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_SEPARATOR(AbPathData__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	var l_abPath int64 = AbPath__new_2(jm_toString_0(l_stringBuffer), TaxFactory__uget_TAXATIONFILENAME(this))
	_ = l_abPath
	if (jexc != 0) {
		return 0
	}
	var l_transformInfoObjectConfigData int64 = TransformInfoObjectConfigData__s_getInstance_0()
	_ = l_transformInfoObjectConfigData
	if (jexc != 0) {
		return 0
	}
	var l_data int64 = jm_get_1__hO(CryptFileReader__new_2(jgetf_UNCRYPTED_EXTENSION(l_transformInfoObjectConfigData), jgetf_ENCRYPTED_EXTENSION(l_transformInfoObjectConfigData)), l_abPath)
	_ = l_data
	if (jexc != 0) {
		return 0
	}
	var l_document int64 = DomDocumentHelper__s_create_1__hS(l_data)
	_ = l_document
	if (jexc != 0) {
		return 0
	}
	var l_taxNameNodeList int64 = jm_getElementsByTagName_1__hS(l_document, TaxData__sget_NAME())
	_ = l_taxNameNodeList
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N73078 bool = true
		_ = jfirst_N73078
		for {
			if (!jfirst_N73078) {
				l_index = ji((l_index + 1))
			}
			jfirst_N73078 = false
			if (!jt(jb((l_index < jm_getLength_0(l_taxNameNodeList))))) {
				break
			}
			var l_node int64 = jm_item_1__hI(l_taxNameNodeList, l_index)
			_ = l_node
			if (jexc != 0) {
				break
			}
			var l_nodeList int64 = jm_getChildNodes_0(l_node)
			_ = l_nodeList
			if (jexc != 0) {
				break
			}
			if jt(jb((l_nodeList != 0))) {
				var l_classNameNode int64 = DomSearchHelper__s_getNode_2__hSO(DynamicObjectData__sget_NAME(), l_nodeList)
				_ = l_classNameNode
				if (jexc != 0) {
					break
				}
				if jt(jb((l_classNameNode != 0))) {
					var l_className int64 = DomNodeHelper__s_getTextNodeValue_1__hO(l_classNameNode)
					_ = l_className
					if (jexc != 0) {
						break
					}
					return jm_getInstance_2__hOS(AbeFactory__s_getInstance_0(), l_abeClientInformation, l_className)
				} else {
					if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAX(LogConfigTypeFactory__s_getInstance_0()))) {
						jm_putF_3__hSOS(TaxFactory__uget_logUtil(this), jr_literal(&jls_70b84d3e28c9, "Class Node Null"), this, jgetf_GET_INSTANCE(TaxFactory__uget_commonStrings(this)))
						if (jexc != 0) {
							break
						}
					}
				}
			} else {
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAX(LogConfigTypeFactory__s_getInstance_0()))) {
					jm_putF_3__hSOS(TaxFactory__uget_logUtil(this), jr_literal(&jls_b7f1dbaae03c, "Tax Name Node Node Children"), this, jgetf_GET_INSTANCE(TaxFactory__uget_commonStrings(this)))
					if (jexc != 0) {
						break
					}
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return SimpleStateTaxModule__new_0()
	return 0
	return 0
}
var jls_55f76e4411ea int64 = 0
var jls_af789b35c3fe int64 = 0
var jls_c5e4182c4714 int64 = 0
var jls_70b84d3e28c9 int64 = 0
var jls_b7f1dbaae03c int64 = 0

