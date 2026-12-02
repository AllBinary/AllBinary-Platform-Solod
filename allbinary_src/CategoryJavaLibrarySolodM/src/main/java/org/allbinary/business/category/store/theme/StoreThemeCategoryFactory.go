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
// jpackage org.allbinary.business.category.store.theme
// jclass StoreThemeCategoryFactory extends Object implements CategoryFactoryInterface
// jfield StoreThemeCategoryFactory logUtil commonStrings transformInfoInterface
var StoreThemeCategoryFactory__sinit int64 = 0
func StoreThemeCategoryFactory__clinit() int64 {
	if (StoreThemeCategoryFactory__sinit != 0) {
		return 0
	}
	StoreThemeCategoryFactory__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func StoreThemeCategoryFactory__initFields(this int64) int64 {
	StoreThemeCategoryFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	StoreThemeCategoryFactory__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreThemeCategoryFactory__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	StoreThemeCategoryFactory__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_CATEGORY(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(StoreThemeCategoryFactory__uget_logUtil(this), jgetf_START(StoreThemeCategoryFactory__uget_commonStrings(this)), this, jr_literal(&jls_2ee7ef5ebaf1, "StoreCategoryFactory(TransformInfoInterface transformInfoInterface)"))
		if (jexc != 0) {
			return 0
		}
	}
	StoreThemeCategoryFactory__uset_transformInfoInterface(this, l_transformInfoInterface)
	return 0
	return 0
}
func StoreThemeCategoryFactory__new_1(p_transformInfoInterface int64) int64 {
	StoreThemeCategoryFactory__clinit()
	var this int64 = jnew(jcid_StoreThemeCategoryFactory, jsize_StoreThemeCategoryFactory)
	_ = this
	StoreThemeCategoryFactory__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StoreThemeCategoryFactory__m_getRootInstance_0(this int64) int64 {
	for {
		var l_categoryPropertiesFactoryInterface int64 = RootStoreThemeCategoryPropertiesFactory__new_1(StoreThemeCategoryFactory__uget_transformInfoInterface(this))
		_ = l_categoryPropertiesFactoryInterface
		if (jexc != 0) {
			break
		}
		return StoreThemeCategory__new_3(StoreThemeCategoryFactory__uget_transformInfoInterface(this), l_categoryPropertiesFactoryInterface, 0)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_ENTITYFACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(StoreThemeCategoryFactory__uget_logUtil(this), jgetf_EXCEPTION(StoreThemeCategoryFactory__uget_commonStrings(this)), this, jr_literal(&jls_c43090ad0753, "getRootInstance()"), l_e)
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
func StoreThemeCategoryFactory__m_getRootInstance_1__pO(this int64, p_categoryAbPath int64) int64 {
	var l_categoryAbPath int64 = p_categoryAbPath
	_ = l_categoryAbPath
	for {
		var l_level int64 = CategoryUtil__s_getPathLevel_1__hO(l_categoryAbPath)
		_ = l_level
		if (jexc != 0) {
			break
		}
		var l_categoryPropertiesFactoryInterface int64 = RootStoreThemeCategoryPropertiesFactory__new_2(StoreThemeCategoryFactory__uget_transformInfoInterface(this), l_categoryAbPath)
		_ = l_categoryPropertiesFactoryInterface
		if (jexc != 0) {
			break
		}
		return StoreThemeCategory__new_3(StoreThemeCategoryFactory__uget_transformInfoInterface(this), l_categoryPropertiesFactoryInterface, l_level)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_ENTITYFACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(StoreThemeCategoryFactory__uget_logUtil(this), jgetf_EXCEPTION(StoreThemeCategoryFactory__uget_commonStrings(this)), this, jr_literal(&jls_d6194812c601, "getRootInstance(String)"), l_e)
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
func StoreThemeCategoryFactory__m_getRootInstanceFromNode_1__pO(this int64, p_node int64) int64 {
	var l_node int64 = p_node
	_ = l_node
	for {
		var l_categoryPropertiesFactoryInterface int64 = RootStoreThemeCategoryPropertiesFactory__new_2(StoreThemeCategoryFactory__uget_transformInfoInterface(this), l_node)
		_ = l_categoryPropertiesFactoryInterface
		if (jexc != 0) {
			break
		}
		var l_categoryPath int64 = AbPath__new_2(CategoryUtil__s_getNameFromNode_1__hO(l_node), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
		_ = l_categoryPath
		if (jexc != 0) {
			break
		}
		var l_level int64 = CategoryUtil__s_getPathLevel_1__hO(l_categoryPath)
		_ = l_level
		if (jexc != 0) {
			break
		}
		return StoreThemeCategory__new_4(StoreThemeCategoryFactory__uget_transformInfoInterface(this), l_node, l_categoryPropertiesFactoryInterface, l_level)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_ENTITYFACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(StoreThemeCategoryFactory__uget_logUtil(this), jgetf_EXCEPTION(StoreThemeCategoryFactory__uget_commonStrings(this)), this, jr_literal(&jls_ad1c97dffb92, "getRootInstance(node)"), l_e)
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
func StoreThemeCategoryFactory__m_getInstance_2__pSI(this int64, p_categoryPath int64, p_level int64) int64 {
	var l_categoryPath int64 = p_categoryPath
	_ = l_categoryPath
	var l_level int64 = p_level
	_ = l_level
	for {
		var l_categoryPropertiesFactoryInterface int64 = CategoryPropertiesFactory__new_1(l_categoryPath)
		_ = l_categoryPropertiesFactoryInterface
		if (jexc != 0) {
			break
		}
		return StoreThemeCategory__new_3(StoreThemeCategoryFactory__uget_transformInfoInterface(this), l_categoryPropertiesFactoryInterface, l_level)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_ENTITYFACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(StoreThemeCategoryFactory__uget_logUtil(this), jgetf_EXCEPTION(StoreThemeCategoryFactory__uget_commonStrings(this)), this, jr_literal(&jls_8b356de26bf7, "getInstance(String, int)"), l_e)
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
func StoreThemeCategoryFactory__m_getInstance_3__pOOS(this int64, p_rootCategoryInterface int64, p_parentCategoryInterface int64, p_categoryPath int64) int64 {
	var l_rootCategoryInterface int64 = p_rootCategoryInterface
	_ = l_rootCategoryInterface
	var l_parentCategoryInterface int64 = p_parentCategoryInterface
	_ = l_parentCategoryInterface
	var l_categoryPath int64 = p_categoryPath
	_ = l_categoryPath
	for {
		var l_categoryPropertiesFactoryInterface int64 = CategoryPropertiesFactory__new_1(l_categoryPath)
		_ = l_categoryPropertiesFactoryInterface
		if (jexc != 0) {
			break
		}
		return StoreThemeCategory__new_4(StoreThemeCategoryFactory__uget_transformInfoInterface(this), l_rootCategoryInterface, l_parentCategoryInterface, l_categoryPropertiesFactoryInterface)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_ENTITYFACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(StoreThemeCategoryFactory__uget_logUtil(this), jgetf_EXCEPTION(StoreThemeCategoryFactory__uget_commonStrings(this)), this, jr_literal(&jls_3153e494956a, "getInstance(CategoryInterface, CategoryInterface , String, int)"), l_e)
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
func StoreThemeCategoryFactory__m_getInstance_2__pOI(this int64, p_node int64, p_level int64) int64 {
	var l_node int64 = p_node
	_ = l_node
	var l_level int64 = p_level
	_ = l_level
	for {
		var l_categoryPropertiesFactoryInterface int64 = CategoryPropertiesFactory__new_1(l_node)
		_ = l_categoryPropertiesFactoryInterface
		if (jexc != 0) {
			break
		}
		return StoreThemeCategory__new_3(StoreThemeCategoryFactory__uget_transformInfoInterface(this), l_categoryPropertiesFactoryInterface, l_level)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_ENTITYFACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(StoreThemeCategoryFactory__uget_logUtil(this), jgetf_EXCEPTION(StoreThemeCategoryFactory__uget_commonStrings(this)), this, jr_literal(&jls_08d826a2d29c, "getInstance(Node, int)"), l_e)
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
func StoreThemeCategoryFactory__m_getInstance_3__pOOO(this int64, p_rootCategoryInterface int64, p_parentCategoryInterface int64, p_node int64) int64 {
	var l_rootCategoryInterface int64 = p_rootCategoryInterface
	_ = l_rootCategoryInterface
	var l_parentCategoryInterface int64 = p_parentCategoryInterface
	_ = l_parentCategoryInterface
	var l_node int64 = p_node
	_ = l_node
	for {
		var l_categoryPropertiesFactoryInterface int64 = CategoryPropertiesFactory__new_1(l_node)
		_ = l_categoryPropertiesFactoryInterface
		if (jexc != 0) {
			break
		}
		return StoreThemeCategory__new_4(StoreThemeCategoryFactory__uget_transformInfoInterface(this), l_rootCategoryInterface, l_parentCategoryInterface, l_categoryPropertiesFactoryInterface)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_ENTITYFACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(StoreThemeCategoryFactory__uget_logUtil(this), jgetf_EXCEPTION(StoreThemeCategoryFactory__uget_commonStrings(this)), this, jr_literal(&jls_51c2cd4be841, "getInstance(CategoryInterface, CategoryInterface, Node, int)"), l_e)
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
func StoreThemeCategoryFactory__m_getInstance_2__pOI(this int64, p_categoryPropertiesHashMap int64, p_level int64) int64 {
	var l_categoryPropertiesHashMap int64 = p_categoryPropertiesHashMap
	_ = l_categoryPropertiesHashMap
	var l_level int64 = p_level
	_ = l_level
	for {
		var l_categoryPropertiesFactoryInterface int64 = CategoryPropertiesFactory__new_1(l_categoryPropertiesHashMap)
		_ = l_categoryPropertiesFactoryInterface
		if (jexc != 0) {
			break
		}
		return StoreThemeCategory__new_3(StoreThemeCategoryFactory__uget_transformInfoInterface(this), l_categoryPropertiesFactoryInterface, l_level)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_ENTITYFACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(StoreThemeCategoryFactory__uget_logUtil(this), jgetf_EXCEPTION(StoreThemeCategoryFactory__uget_commonStrings(this)), this, jr_literal(&jls_faa00345080b, "getInstance(HashMap)"), l_e)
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
func StoreThemeCategoryFactory__m_getInstance_3__pOOO(this int64, p_rootCategoryInterface int64, p_parentCategoryInterface int64, p_categoryPropertiesHashMap int64) int64 {
	var l_rootCategoryInterface int64 = p_rootCategoryInterface
	_ = l_rootCategoryInterface
	var l_parentCategoryInterface int64 = p_parentCategoryInterface
	_ = l_parentCategoryInterface
	var l_categoryPropertiesHashMap int64 = p_categoryPropertiesHashMap
	_ = l_categoryPropertiesHashMap
	for {
		var l_categoryPropertiesFactoryInterface int64 = CategoryPropertiesFactory__new_1(l_categoryPropertiesHashMap)
		_ = l_categoryPropertiesFactoryInterface
		if (jexc != 0) {
			break
		}
		return StoreThemeCategory__new_4(StoreThemeCategoryFactory__uget_transformInfoInterface(this), l_rootCategoryInterface, l_parentCategoryInterface, l_categoryPropertiesFactoryInterface)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_ENTITYFACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(StoreThemeCategoryFactory__uget_logUtil(this), jgetf_EXCEPTION(StoreThemeCategoryFactory__uget_commonStrings(this)), this, jr_literal(&jls_e69e49289a95, "getInstance(CategoryInterface, CategoryInterface, HashMap)"), l_e)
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
var jls_2ee7ef5ebaf1 int64 = 0
var jls_c43090ad0753 int64 = 0
var jls_d6194812c601 int64 = 0
var jls_ad1c97dffb92 int64 = 0
var jls_8b356de26bf7 int64 = 0
var jls_3153e494956a int64 = 0
var jls_08d826a2d29c int64 = 0
var jls_51c2cd4be841 int64 = 0
var jls_faa00345080b int64 = 0
var jls_e69e49289a95 int64 = 0

