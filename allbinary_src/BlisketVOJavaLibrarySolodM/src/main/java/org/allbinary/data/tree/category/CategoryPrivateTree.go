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
// jpackage org.allbinary.data.tree.category
// jclass CategoryPrivateTree extends Object
// jfield CategoryPrivateTree logUtil categoryFactoryInterface
var CategoryPrivateTree__sinit int64 = 0
func CategoryPrivateTree__clinit() int64 {
	if (CategoryPrivateTree__sinit != 0) {
		return 0
	}
	CategoryPrivateTree__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func CategoryPrivateTree__initFields(this int64) int64 {
	CategoryPrivateTree__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CategoryPrivateTree__init_1(this int64, p_categoryFactoryInterface int64) int64 {
	var l_categoryFactoryInterface int64 = p_categoryFactoryInterface
	_ = l_categoryFactoryInterface
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CategoryPrivateTree__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_CATEGORY(LogConfigTypeFactory__s_getInstance_0()))) {
		var l_commonStrings int64 = CommonStrings__s_getInstance_0()
		_ = l_commonStrings
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(CategoryPrivateTree__uget_logUtil(this), jgetf_START(l_commonStrings), this, jr_literal(&jls_0979c49707ef, "CategoryPrivateTree(CategoryFactoryInterface categoryFactoryInterface)"))
		if (jexc != 0) {
			return 0
		}
	}
	CategoryPrivateTree__uset_categoryFactoryInterface(this, l_categoryFactoryInterface)
	return 0
	return 0
}
func CategoryPrivateTree__new_1(p_categoryFactoryInterface int64) int64 {
	CategoryPrivateTree__clinit()
	var this int64 = jnew(jcid_CategoryPrivateTree, jsize_CategoryPrivateTree)
	_ = this
	CategoryPrivateTree__init_1(this, p_categoryFactoryInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CategoryPrivateTree__m_save_1__pO(this int64, p_categoryInterface int64) int64 {
	var l_categoryInterface int64 = p_categoryInterface
	_ = l_categoryInterface
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(CategoryPrivateTree__uget_logUtil(this), jr_concat(jr_literal(&jls_0b10c689b515, "Saving Category File: "), jr_strOf(jm_getFilePath_0(l_categoryInterface))), this, jr_literal(&jls_4359c699362f, "save()"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_document int64 = jm_toXmlDoc_0(CategoryComponent__new_1(l_categoryInterface))
	_ = l_document
	if (jexc != 0) {
		return 0
	}
	var l_cryptFileWriter int64 = CryptFileWriter__new_2(jgetf_UNCRYPTED_EXTENSION(CategoryData__s_getInstance_0()), jgetf_ENCRYPTED_EXTENSION(CategoryData__s_getInstance_0()))
	_ = l_cryptFileWriter
	if (jexc != 0) {
		return 0
	}
	jm_write_2__hUO(l_cryptFileWriter, jm_getFilePath_0(l_categoryInterface), l_document)
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(CategoryPrivateTree__uget_logUtil(this), jr_literal(&jls_b2686d326fe7, "end"), this, jr_literal(&jls_4359c699362f, "save()"))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func CategoryPrivateTree__m_delete_1__pO(this int64, p_categoryInterface int64) int64 {
	var l_categoryInterface int64 = p_categoryInterface
	_ = l_categoryInterface
	if jt(jm_isLeaf_0(l_categoryInterface)) {
		var l_categoryFile int64 = AbFile__s_createAbFileFromAbPath_1__hU(jm_getFilePath_0(l_categoryInterface))
		_ = l_categoryFile
		if (jexc != 0) {
			return 0
		}
		if jt(jm_delete_0(l_categoryFile)) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(CategoryPrivateTree__uget_logUtil(this), jr_concat(jr_literal(&jls_a8952746f04b, "Removed: "), jr_strOf(jm_getFilePath_0(l_categoryInterface))), this, jr_literal(&jls_592d4323b9a6, "delete(CategoryInterface)"))
				if (jexc != 0) {
					return 0
				}
			}
		}
	} else {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(CategoryPrivateTree__uget_logUtil(this), jr_literal(&jls_740a03e7dc4f, "Not a leaf unable to remove"), this, jr_literal(&jls_592d4323b9a6, "delete(CategoryInterface)"))
			if (jexc != 0) {
				return 0
			}
		}
	}
	return 0
	return 0
}
var jls_0979c49707ef int64 = 0
var jls_0b10c689b515 int64 = 0
var jls_4359c699362f int64 = 0
var jls_b2686d326fe7 int64 = 0
var jls_a8952746f04b int64 = 0
var jls_592d4323b9a6 int64 = 0
var jls_740a03e7dc4f int64 = 0

