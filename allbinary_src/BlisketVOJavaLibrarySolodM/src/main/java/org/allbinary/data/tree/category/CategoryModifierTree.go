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
// jclass CategoryModifierTree extends CategoryPrivateTree implements CategoryModifierTreeInterface
// jfield CategoryModifierTree logUtil commonStrings directory
var CategoryModifierTree__sinit int64 = 0
func CategoryModifierTree__clinit() int64 {
	if (CategoryModifierTree__sinit != 0) {
		return 0
	}
	CategoryModifierTree__sinit = 1
	CategoryPrivateTree__clinit()
	return 0
	return 0
}
func CategoryModifierTree__initFields(this int64) int64 {
	CategoryModifierTree__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	CategoryModifierTree__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	CategoryModifierTree__uset_directory(this, Directory__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CategoryModifierTree__init_1(this int64, p_categoryFactoryInterface int64) int64 {
	var l_categoryFactoryInterface int64 = p_categoryFactoryInterface
	_ = l_categoryFactoryInterface
	CategoryPrivateTree__init_1(this, l_categoryFactoryInterface)
	if (jexc != 0) {
		return 0
	}
	CategoryModifierTree__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_CATEGORY(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(CategoryModifierTree__uget_logUtil(this), jgetf_START(CategoryModifierTree__uget_commonStrings(this)), this, jr_literal(&jls_f47282986a53, "CategoryModifierTree(CategoryFactoryInterface categoryFactoryInterface)"))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func CategoryModifierTree__new_1(p_categoryFactoryInterface int64) int64 {
	CategoryModifierTree__clinit()
	var this int64 = jnew(jcid_CategoryModifierTree, jsize_CategoryModifierTree)
	_ = this
	CategoryModifierTree__init_1(this, p_categoryFactoryInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CategoryModifierTree__m_insert_2__pOO(this int64, p_parentCategoryInterface int64, p_newChildCategoryInterface int64) int64 {
	var l_parentCategoryInterface int64 = p_parentCategoryInterface
	_ = l_parentCategoryInterface
	var l_newChildCategoryInterface int64 = p_newChildCategoryInterface
	_ = l_newChildCategoryInterface
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_CATEGORY(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(CategoryModifierTree__uget_logUtil(this), jr_literal(&jls_47890eb176ea, "Inserting"), this, jr_literal(&jls_aa15dcbfb86f, "insert()"))
			if (jexc != 0) {
				break
			}
		}
		if jt(jm_booleanValue_0(jm_isValid_0(l_parentCategoryInterface))) {
			jm_addChild_1__hO(l_parentCategoryInterface, l_newChildCategoryInterface)
			if (jexc != 0) {
				break
			}
			var l_directoryToBeCreatedAbPath int64 = AbPath__new_2(jr_concat(jm_toString_0(jm_getRootFilePath_0(l_newChildCategoryInterface)), jm_toString_0(jm_getPath_0(l_newChildCategoryInterface))), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
			_ = l_directoryToBeCreatedAbPath
			if (jexc != 0) {
				break
			}
			jm_create_1__hO(CategoryModifierTree__uget_directory(this), l_directoryToBeCreatedAbPath)
			if (jexc != 0) {
				break
			}
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_CATEGORY(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(CategoryModifierTree__uget_logUtil(this), jr_literal(&jls_4b4a49c460d5, "Saving"), this, jr_literal(&jls_aa15dcbfb86f, "insert()"))
				if (jexc != 0) {
					break
				}
			}
			jm_save_1__hO(this, l_parentCategoryInterface)
			if (jexc != 0) {
				break
			}
			jm_save_1__hO(this, l_newChildCategoryInterface)
			if (jexc != 0) {
				break
			}
		} else {
			jthrow(Exception__new_1(jr_literal(&jls_5451fa6da5d0, "Will Not Add Null Category")))
			if (jexc != 0) {
				break
			}
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(CategoryModifierTree__uget_logUtil(this), jgetf_FAILURE(CategoryModifierTree__uget_commonStrings(this)), this, jr_literal(&jls_67d0156b6733, "insert"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CategoryModifierTree__m_delete_2__pOO(this int64, p_parentCategoryInterface int64, p_existingChildCategoryInterface int64) int64 {
	var l_parentCategoryInterface int64 = p_parentCategoryInterface
	_ = l_parentCategoryInterface
	var l_existingChildCategoryInterface int64 = p_existingChildCategoryInterface
	_ = l_existingChildCategoryInterface
	for {
		if jt(jm_booleanValue_0(jm_isValid_0(l_parentCategoryInterface))) {
			jm_addChild_1__hO(l_parentCategoryInterface, l_existingChildCategoryInterface)
			if (jexc != 0) {
				break
			}
			var l_directoryToBeDeletedAbPath int64 = AbPath__new_2(jr_concat(jm_toString_0(jm_getRootFilePath_0(l_existingChildCategoryInterface)), jm_toString_0(jm_getPath_0(l_existingChildCategoryInterface))), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
			_ = l_directoryToBeDeletedAbPath
			if (jexc != 0) {
				break
			}
			jm_delete_1__hO(this, l_existingChildCategoryInterface)
			if (jexc != 0) {
				break
			}
			jm_removeChild_1__hO(l_parentCategoryInterface, l_existingChildCategoryInterface)
			if (jexc != 0) {
				break
			}
			jm_save_1__hO(this, l_parentCategoryInterface)
			if (jexc != 0) {
				break
			}
			jm_remove_1__hO(CategoryModifierTree__uget_directory(this), l_directoryToBeDeletedAbPath)
			if (jexc != 0) {
				break
			}
		} else {
			jthrow(Exception__new_1(jr_literal(&jls_5451fa6da5d0, "Will Not Add Null Category")))
			if (jexc != 0) {
				break
			}
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(CategoryModifierTree__uget_logUtil(this), jgetf_FAILURE(CategoryModifierTree__uget_commonStrings(this)), this, jgetf_delete(CategoryModifierTree__uget_commonStrings(this)), l_e)
			if (jexc != 0) {
				return 0
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_f47282986a53 int64 = 0
var jls_47890eb176ea int64 = 0
var jls_aa15dcbfb86f int64 = 0
var jls_4b4a49c460d5 int64 = 0
var jls_5451fa6da5d0 int64 = 0
var jls_67d0156b6733 int64 = 0

