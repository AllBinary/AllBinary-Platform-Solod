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
// jclass CategoryView extends Object implements DomNodeInterface
// jfield CategoryView logUtil categoryInterface
var CategoryView__sinit int64 = 0
func CategoryView__clinit() int64 {
	if (CategoryView__sinit != 0) {
		return 0
	}
	CategoryView__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func CategoryView__initFields(this int64) int64 {
	CategoryView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CategoryView__init_1(this int64, p_categoryInterface int64) int64 {
	var l_categoryInterface int64 = p_categoryInterface
	_ = l_categoryInterface
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CategoryView__initFields(this)
	CategoryView__uset_categoryInterface(this, l_categoryInterface)
	return 0
	return 0
}
func CategoryView__new_1(p_categoryInterface int64) int64 {
	CategoryView__clinit()
	var this int64 = jnew(jcid_CategoryView, jsize_CategoryView)
	_ = this
	CategoryView__init_1(this, p_categoryInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CategoryView__m_getCategoryInterface_0(this int64) int64 {
	return CategoryView__uget_categoryInterface(this)
	return 0
	return 0
}
func CategoryView__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_node int64 = jm_createElement_1__hS(l_document, jgetf_NAME(CategoryData__s_getInstance_0()))
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	var l_childCategoryVector int64 = jm_getChildNodes_0(CategoryView__uget_categoryInterface(this))
	_ = l_childCategoryVector
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_CATEGORY(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(CategoryView__uget_logUtil(this), jr_concat(jr_literal(&jls_1e969fbd2add, "Number Of Children: "), jr_strOfLong(jm_size_0(l_childCategoryVector))), this, jr_literal(&jls_8cdc0846775d, "toXmlNode"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_size int64 = jm_size_0(l_childCategoryVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_i int64 = 0
		_ = l_i
		var jfirst_N69977 bool = true
		_ = jfirst_N69977
		for {
			if (!jfirst_N69977) {
				l_i = ji((l_i + 1))
			}
			jfirst_N69977 = false
			if (!jt(jb((l_i < l_size)))) {
				break
			}
			var l_anyType int64 = jm_get_1__hI(l_childCategoryVector, l_i)
			_ = l_anyType
			if (jexc != 0) {
				break
			}
			var l_categoryPropertiesInterface int64 = 0
			_ = l_categoryPropertiesInterface
			if jt(InterfaceUtil__s_isImplemented_2__hSO(jr_literal(&jls_604628862b40, "CategoryPropertiesInterface"), l_anyType)) {
				l_categoryPropertiesInterface = l_anyType
			} else if jt(InterfaceUtil__s_isImplemented_2__hSO(jr_literal(&jls_a2c7ce8e28ec, "CategoryInterface"), l_anyType)) {
				var l_categoryInterface int64 = l_anyType
				_ = l_categoryInterface
				l_categoryPropertiesInterface = jm_getProperties_0(l_categoryInterface)
				if (jexc != 0) {
					break
				}
			} else {
				var l_isImpl int64 = InterfaceUtil__s_viewAll_2__hUS(jr_classNameOf(l_anyType), jgetf_NEW_LINE(CommonSeps__s_getInstance_0()))
				_ = l_isImpl
				if (jexc != 0) {
					break
				}
				jthrow(Exception__new_1(jr_concat(jr_concat(jr_literal(&jls_67383bbf25d9, "CategoryView found unknown object.\x0a"), jr_literal(&jls_484f42b894ae, "Show Testing:")), l_isImpl)))
				if (jexc != 0) {
					break
				}
			}
			var l_childCategoryNode int64 = jm_toXmlNode_1__hO(CategoryPropertiesView__new_1(l_categoryPropertiesInterface), l_document)
			_ = l_childCategoryNode
			if (jexc != 0) {
				break
			}
			jm_appendChild_1__hO(l_node, l_childCategoryNode)
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_node
	return 0
	return 0
}
var jls_1e969fbd2add int64 = 0
var jls_8cdc0846775d int64 = 0
var jls_604628862b40 int64 = 0
var jls_a2c7ce8e28ec int64 = 0
var jls_67383bbf25d9 int64 = 0
var jls_484f42b894ae int64 = 0

