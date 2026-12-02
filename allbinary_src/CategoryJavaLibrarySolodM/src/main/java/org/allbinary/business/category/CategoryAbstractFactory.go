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
// jpackage org.allbinary.business.category
// jclass CategoryAbstractFactory extends Object implements CategoryFactoryInterface
// jfield CategoryAbstractFactory logUtil commonStrings
var CategoryAbstractFactory__sinit int64 = 0
func CategoryAbstractFactory__clinit() int64 {
	if (CategoryAbstractFactory__sinit != 0) {
		return 0
	}
	CategoryAbstractFactory__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func CategoryAbstractFactory__initFields(this int64) int64 {
	CategoryAbstractFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	CategoryAbstractFactory__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CategoryAbstractFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CategoryAbstractFactory__initFields(this)
	return 0
	return 0
}
func CategoryAbstractFactory__new_0() int64 {
	CategoryAbstractFactory__clinit()
	var this int64 = jnew(jcid_CategoryAbstractFactory, jsize_CategoryAbstractFactory)
	_ = this
	CategoryAbstractFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CategoryAbstractFactory__m_getRootInstance_0(this int64) int64 {
	jthrow(RuntimeException__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CategoryAbstractFactory__m_getRootInstance_1__pO(this int64, p_categoryAbPath int64) int64 {
	var l_categoryAbPath int64 = p_categoryAbPath
	_ = l_categoryAbPath
	jthrow(RuntimeException__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CategoryAbstractFactory__m_getRootInstanceFromNode_1__pO(this int64, p_node int64) int64 {
	var l_node int64 = p_node
	_ = l_node
	jthrow(RuntimeException__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CategoryAbstractFactory__m_getInstance_1__pS(this int64, p_categoryName int64) int64 {
	var l_categoryName int64 = p_categoryName
	_ = l_categoryName
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_CATEGORY(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(CategoryAbstractFactory__uget_logUtil(this), jgetf_START(CategoryAbstractFactory__uget_commonStrings(this)), this, jr_literal(&jls_dd496ec2bd6c, "getInstance(String)"))
			if (jexc != 0) {
				break
			}
		}
		var l_categoryPropertiesFactoryInterface int64 = CategoryPropertiesFactory__new_1(l_categoryName)
		_ = l_categoryPropertiesFactoryInterface
		if (jexc != 0) {
			break
		}
		return Category__new_1(l_categoryPropertiesFactoryInterface)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_ENTITYFACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(CategoryAbstractFactory__uget_logUtil(this), jgetf_EXCEPTION(CategoryAbstractFactory__uget_commonStrings(this)), this, jr_literal(&jls_8b356de26bf7, "getInstance(String, int)"), l_e)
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
func CategoryAbstractFactory__m_getInstance_3__pOOS(this int64, p_rootCategoryInterface int64, p_parentCategoryInterface int64, p_categoryName int64) int64 {
	var l_rootCategoryInterface int64 = p_rootCategoryInterface
	_ = l_rootCategoryInterface
	var l_parentCategoryInterface int64 = p_parentCategoryInterface
	_ = l_parentCategoryInterface
	var l_categoryName int64 = p_categoryName
	_ = l_categoryName
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_CATEGORY(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(CategoryAbstractFactory__uget_logUtil(this), jgetf_START(CategoryAbstractFactory__uget_commonStrings(this)), this, jr_literal(&jls_7e7afdfd5d86, "getInstance(CategoryInterface, CategoryInterface, String)"))
			if (jexc != 0) {
				break
			}
		}
		var l_categoryPropertiesFactoryInterface int64 = CategoryPropertiesFactory__new_1(l_categoryName)
		_ = l_categoryPropertiesFactoryInterface
		if (jexc != 0) {
			break
		}
		return Category__new_3(l_rootCategoryInterface, l_parentCategoryInterface, l_categoryPropertiesFactoryInterface)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_ENTITYFACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(CategoryAbstractFactory__uget_logUtil(this), jgetf_EXCEPTION(CategoryAbstractFactory__uget_commonStrings(this)), this, jr_literal(&jls_3153e494956a, "getInstance(CategoryInterface, CategoryInterface , String, int)"), l_e)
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
func CategoryAbstractFactory__m_getInstance_1__pO(this int64, p_node int64) int64 {
	var l_node int64 = p_node
	_ = l_node
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_CATEGORY(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(CategoryAbstractFactory__uget_logUtil(this), jgetf_START(CategoryAbstractFactory__uget_commonStrings(this)), this, jr_literal(&jls_2eae597b8bd1, "getInstance(Node)"))
			if (jexc != 0) {
				break
			}
		}
		var l_categoryPropertiesFactoryInterface int64 = CategoryPropertiesFactory__new_1(l_node)
		_ = l_categoryPropertiesFactoryInterface
		if (jexc != 0) {
			break
		}
		return Category__new_1(l_categoryPropertiesFactoryInterface)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_ENTITYFACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(CategoryAbstractFactory__uget_logUtil(this), jgetf_EXCEPTION(CategoryAbstractFactory__uget_commonStrings(this)), this, jr_literal(&jls_08d826a2d29c, "getInstance(Node, int)"), l_e)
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
func CategoryAbstractFactory__m_getInstance_3__pOOO(this int64, p_rootCategoryInterface int64, p_parentCategoryInterface int64, p_node int64) int64 {
	var l_rootCategoryInterface int64 = p_rootCategoryInterface
	_ = l_rootCategoryInterface
	var l_parentCategoryInterface int64 = p_parentCategoryInterface
	_ = l_parentCategoryInterface
	var l_node int64 = p_node
	_ = l_node
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_CATEGORY(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(CategoryAbstractFactory__uget_logUtil(this), jgetf_START(CategoryAbstractFactory__uget_commonStrings(this)), this, jr_literal(&jls_2f6c8c073fdb, "getInstance(CategoryInterface, CategoryInterface, Node)"))
			if (jexc != 0) {
				break
			}
		}
		var l_categoryPropertiesFactoryInterface int64 = CategoryPropertiesFactory__new_1(l_node)
		_ = l_categoryPropertiesFactoryInterface
		if (jexc != 0) {
			break
		}
		return Category__new_3(l_rootCategoryInterface, l_parentCategoryInterface, l_categoryPropertiesFactoryInterface)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_ENTITYFACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(CategoryAbstractFactory__uget_logUtil(this), jgetf_EXCEPTION(CategoryAbstractFactory__uget_commonStrings(this)), this, jr_literal(&jls_51c2cd4be841, "getInstance(CategoryInterface, CategoryInterface, Node, int)"), l_e)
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
func CategoryAbstractFactory__m_getInstance_3__pOOO(this int64, p_rootCategoryInterface int64, p_parentCategoryInterface int64, p_categoryPropertiesHashMap int64) int64 {
	var l_rootCategoryInterface int64 = p_rootCategoryInterface
	_ = l_rootCategoryInterface
	var l_parentCategoryInterface int64 = p_parentCategoryInterface
	_ = l_parentCategoryInterface
	var l_categoryPropertiesHashMap int64 = p_categoryPropertiesHashMap
	_ = l_categoryPropertiesHashMap
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_CATEGORY(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(CategoryAbstractFactory__uget_logUtil(this), jgetf_START(CategoryAbstractFactory__uget_commonStrings(this)), this, jr_literal(&jls_e69e49289a95, "getInstance(CategoryInterface, CategoryInterface, HashMap)"))
			if (jexc != 0) {
				break
			}
		}
		var l_categoryPropertiesFactoryInterface int64 = CategoryPropertiesFactory__new_1(l_categoryPropertiesHashMap)
		_ = l_categoryPropertiesFactoryInterface
		if (jexc != 0) {
			break
		}
		return Category__new_3(l_rootCategoryInterface, l_parentCategoryInterface, l_categoryPropertiesFactoryInterface)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_CATEGORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(CategoryAbstractFactory__uget_logUtil(this), jgetf_EXCEPTION(CategoryAbstractFactory__uget_commonStrings(this)), this, jr_literal(&jls_e69e49289a95, "getInstance(CategoryInterface, CategoryInterface, HashMap)"), l_e)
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
var jls_dd496ec2bd6c int64 = 0
var jls_8b356de26bf7 int64 = 0
var jls_7e7afdfd5d86 int64 = 0
var jls_3153e494956a int64 = 0
var jls_2eae597b8bd1 int64 = 0
var jls_08d826a2d29c int64 = 0
var jls_2f6c8c073fdb int64 = 0
var jls_51c2cd4be841 int64 = 0
var jls_e69e49289a95 int64 = 0

