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
// jpackage admin.taghelpers
// jclass CategoryRequestHelper extends ModifyTable
// jfield CategoryRequestHelper logUtil pageContext hashMap request categoryLoaderInterface categoryInterface childCategoryInterface transformInfoInterface
var CategoryRequestHelper__sinit int64 = 0
var CategoryRequestHelper__sv_categoryRequest int64 = 0
func CategoryRequestHelper__sget_categoryRequest() int64 {
	CategoryRequestHelper__clinit()
	return CategoryRequestHelper__sv_categoryRequest
	return 0
}
func CategoryRequestHelper__sset_categoryRequest(v int64) int64 {
	CategoryRequestHelper__clinit()
	CategoryRequestHelper__sv_categoryRequest = v
	return v
	return 0
}
func CategoryRequestHelper__clinit() int64 {
	if (CategoryRequestHelper__sinit != 0) {
		return 0
	}
	CategoryRequestHelper__sinit = 1
	ModifyTable__clinit()
	CategoryRequestHelper__sv_categoryRequest = jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_ac7326fd75cb, "<")), jgetf_REQUEST(CategoryData__s_getInstance_0())), jr_literal(&jls_536e5a433e1e, ">")))
	return 0
	return 0
}
func CategoryRequestHelper__initFields(this int64) int64 {
	CategoryRequestHelper__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CategoryRequestHelper__init_2(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	ModifyTable__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CategoryRequestHelper__initFields(this)
	for {
		CategoryRequestHelper__uset_request(this, jm_getRequest_0(l_pageContext))
		if (jexc != 0) {
			break
		}
		CategoryRequestHelper__uset_pageContext(this, l_pageContext)
		CategoryRequestHelper__uset_hashMap(this, l_hashMap)
		jm_getXmlData_0(this)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(CategoryRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(CategoryRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_2b3ef5a9487a, "CategoryRequestHelper()"), l_e)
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
func CategoryRequestHelper__new_2(p_hashMap int64, p_pageContext int64) int64 {
	CategoryRequestHelper__clinit()
	var this int64 = jnew(jcid_CategoryRequestHelper, jsize_CategoryRequestHelper)
	_ = this
	CategoryRequestHelper__init_2(this, p_hashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CategoryRequestHelper__m_getXmlData_0(this int64) int64 {
	for {
		var l_map int64 = jm_getParameterMap_0(CategoryRequestHelper__uget_request(this))
		_ = l_map
		if (jexc != 0) {
			break
		}
		var l_categoryData int64 = CategoryData__s_getInstance_0()
		_ = l_categoryData
		if (jexc != 0) {
			break
		}
		var l_keys int64 = jm_keySet_0(l_map)
		_ = l_keys
		if (jexc != 0) {
			break
		}
		var l_keyArray int64 = jm_toArray_0(l_keys)
		_ = l_keyArray
		if (jexc != 0) {
			break
		}
		var l_size int64 = jr_alen(l_keyArray)
		_ = l_size
		if jt(jb((l_size > 0))) {
			var l_xmlRequest int64 = jr_aget(l_keyArray, 0)
			_ = l_xmlRequest
			if (jexc != 0) {
				break
			}
			var l_index int64 = 1
			_ = l_index
			for jt(jb((jt(jb((l_index < l_size))) && jt(jnot(jm_startsWith_1__hS(l_xmlRequest, CategoryRequestHelper__sget_categoryRequest())))))) {
				l_xmlRequest = jr_aget(l_keyArray, l_index)
				if (jexc != 0) {
					break
				}
				if jt(jm_startsWith_1__hS(l_xmlRequest, CategoryRequestHelper__sget_categoryRequest())) {
					break
				}
			}
			if (jexc != 0) {
				break
			}
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPER(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(CategoryRequestHelper__uget_logUtil(this), l_xmlRequest, this, jr_literal(&jls_70dec1119811, "getXmlData()"))
				if (jexc != 0) {
					break
				}
			}
			var l_document int64 = DomDocumentHelper__s_create_1__hS(l_xmlRequest)
			_ = l_document
			if (jexc != 0) {
				break
			}
			var l_requestNode int64 = DomSearchHelper__s_getNode_2__hSU(jgetf_REQUEST(l_categoryData), jm_getChildNodes_0(l_document))
			_ = l_requestNode
			if (jexc != 0) {
				break
			}
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPER(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(CategoryRequestHelper__uget_logUtil(this), XmlDocumentHelper__s_toString_1__hO(l_document), this, jr_literal(&jls_70dec1119811, "getXmlData()"))
				if (jexc != 0) {
					break
				}
			}
			jm_setCategoryLoader_1__hO(this, l_requestNode)
			if (jexc != 0) {
				break
			}
			var l_parentCategoryNode int64 = DomSearchHelper__s_getNode_2__hSU(jgetf_PARENT(l_categoryData), jm_getChildNodes_0(l_requestNode))
			_ = l_parentCategoryNode
			if (jexc != 0) {
				break
			}
			var l_categoryNode int64 = DomSearchHelper__s_getNode_2__hSU(jgetf_NAME(l_categoryData), jm_getChildNodes_0(l_parentCategoryNode))
			_ = l_categoryNode
			if (jexc != 0) {
				break
			}
			CategoryRequestHelper__uset_categoryInterface(this, jm_getRootInstanceFromNode_1__hO(StoreCategoryFactory__new_1(CategoryRequestHelper__uget_transformInfoInterface(this)), l_categoryNode))
			if (jexc != 0) {
				break
			}
			CategoryRequestHelper__uset_categoryInterface(this, jm_get_1__hO(CategoryRequestHelper__uget_categoryLoaderInterface(this), CategoryRequestHelper__uget_categoryInterface(this)))
			if (jexc != 0) {
				break
			}
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPER(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_log_0(CategoryRequestHelper__uget_categoryInterface(this))
				if (jexc != 0) {
					break
				}
				jm_putF_3__hSOS(CategoryRequestHelper__uget_logUtil(this), jr_literal(&jls_ac7cd36b37c5, "Loaded Parent Category"), this, jr_literal(&jls_70dec1119811, "getXmlData()"))
				if (jexc != 0) {
					break
				}
			}
			var l_childCategoryNode int64 = DomSearchHelper__s_getNodeNoThrow_2__hSU(jgetf_NAME(l_categoryData), jm_getChildNodes_0(l_requestNode))
			_ = l_childCategoryNode
			if (jexc != 0) {
				break
			}
			if jt(jb((l_childCategoryNode != 0))) {
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPER(LogConfigTypeFactory__s_getInstance_0()))) {
					jm_putF_3__hSOS(CategoryRequestHelper__uget_logUtil(this), jr_literal(&jls_52d5a536bb50, "Loading Child Category"), this, jr_literal(&jls_70dec1119811, "getXmlData()"))
					if (jexc != 0) {
						break
					}
				}
				CategoryRequestHelper__uset_childCategoryInterface(this, jm_getInstance_1__hO(StoreCategoryFactory__new_1(CategoryRequestHelper__uget_transformInfoInterface(this)), l_childCategoryNode))
				if (jexc != 0) {
					break
				}
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPER(LogConfigTypeFactory__s_getInstance_0()))) {
					jm_log_0(CategoryRequestHelper__uget_childCategoryInterface(this))
					if (jexc != 0) {
						break
					}
					jm_putF_3__hSOS(CategoryRequestHelper__uget_logUtil(this), jr_literal(&jls_cbd529850c0b, "Loaded Child Category"), this, jr_literal(&jls_70dec1119811, "getXmlData()"))
					if (jexc != 0) {
						break
					}
				}
			} else {
				CategoryRequestHelper__uset_childCategoryInterface(this, CategoryRequestHelper__uget_categoryInterface(this))
			}
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(CategoryRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(CategoryRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_70dec1119811, "getXmlData()"), l_e)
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
func CategoryRequestHelper__m_setCategoryLoader_1__pO(this int64, p_requestNode int64) int64 {
	var l_requestNode int64 = p_requestNode
	_ = l_requestNode
	var l_storeNameNode int64 = DomSearchHelper__s_getNode_2__hSU(jgetf_NAME(StoreFrontData__s_getInstance_0()), jm_getChildNodes_0(l_requestNode))
	_ = l_storeNameNode
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_storeNameNode != 0))) {
		var l_storeName int64 = DomNodeHelper__s_getTextNodeValue_1__hO(l_storeNameNode)
		_ = l_storeName
		if (jexc != 0) {
			return 0
		}
		if jt(jb((l_storeName != 0))) {
			var l_storeFrontInterface int64 = StoreFrontFactory__s_getInstance_1__hS(l_storeName)
			_ = l_storeFrontInterface
			if (jexc != 0) {
				return 0
			}
			CategoryRequestHelper__uset_transformInfoInterface(this, TransformInfoBasic__new_3(l_storeFrontInterface, CategoryRequestHelper__uget_hashMap(this), CategoryRequestHelper__uget_pageContext(this)))
			if (jexc != 0) {
				return 0
			}
			if jt(jb((CategoryRequestHelper__uget_transformInfoInterface(this) == 0))) {
				jthrow(Exception__new_1(jr_literal(&jls_64c9f397f0a6, "TransformInfo null")))
				if (jexc != 0) {
					return 0
				}
			}
			var l_storeCategoryFactory int64 = StoreCategoryFactory__new_1(CategoryRequestHelper__uget_transformInfoInterface(this))
			_ = l_storeCategoryFactory
			if (jexc != 0) {
				return 0
			}
			CategoryRequestHelper__uset_categoryLoaderInterface(this, CategoryLoaderFactory__s_getInstance_1__hO(l_storeCategoryFactory))
			if (jexc != 0) {
				return 0
			}
		} else {
			jthrow(Exception__new_1(jr_concat(jr_literal(&jls_8b7c7c500435, "Store Name Error: "), l_storeName)))
			if (jexc != 0) {
				return 0
			}
		}
	}
	return 0
	return 0
}
func CategoryRequestHelper__m_insert_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_50836c5bb042, "Successfully Added the following to the Category table")
		_ = l_success
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(CategoryRequestHelper__uget_logUtil(this), jr_literal(&jls_aa88c5290177, "inserting"), this, jr_literal(&jls_aa15dcbfb86f, "insert()"))
			if (jexc != 0) {
				break
			}
		}
		jm_insert_2__hOO(CategoryRequestHelper__uget_categoryLoaderInterface(this), CategoryRequestHelper__uget_categoryInterface(this), CategoryRequestHelper__uget_childCategoryInterface(this))
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(CategoryRequestHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_aa15dcbfb86f, "insert()"))
			if (jexc != 0) {
				break
			}
		}
		return l_success
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_2b817252fa95, "Failed to add item to Category")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(CategoryRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(CategoryRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_aa15dcbfb86f, "insert()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return l_error
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CategoryRequestHelper__m_delete_0(this int64) int64 {
	for {
		var l_success int64 = jr_concat(jr_concat(jr_concat(jr_literal(&jls_95ab7741fea7, "Successfully Removed "), jgetf_NAME(CategoryData__s_getInstance_0())), jr_literal(&jls_5092420e388b, "=")), jr_strOf(jm_getPath_0(CategoryRequestHelper__uget_childCategoryInterface(this))))
		_ = l_success
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(CategoryRequestHelper__uget_logUtil(this), jr_literal(&jls_901ca4a2cb2a, "Deleting"), this, jr_literal(&jls_096090baca91, "delete()"))
			if (jexc != 0) {
				break
			}
		}
		jm_delete_2__hOO(CategoryRequestHelper__uget_categoryLoaderInterface(this), CategoryRequestHelper__uget_categoryInterface(this), CategoryRequestHelper__uget_childCategoryInterface(this))
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(CategoryRequestHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_096090baca91, "delete()"))
			if (jexc != 0) {
				break
			}
		}
		return l_success
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		for {
			var l_error int64 = jr_concat(jr_literal(&jls_8559c6efc0b3, "Failed to remove category: "), jr_strOf(jm_getPath_0(CategoryRequestHelper__uget_childCategoryInterface(this))))
			_ = l_error
			if (jexc != 0) {
				break
			}
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_put_4__hSOSU(CategoryRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(CategoryRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_096090baca91, "delete()"), l_e)
				if (jexc != 0) {
					break
				}
			}
			return l_error
			break
		}
		if ((jexc != 0) && (jr_catch(jcid_Exception))) {
			var l_e2 int64 = jexc
			_ = l_e2
			jexc = 0
			var l_error int64 = jr_literal(&jls_cabc1a5ff0f3, "Failed to remove category and show the path of the failed category")
			_ = l_error
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_put_4__hSOSU(CategoryRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(CategoryRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_096090baca91, "delete()"), l_e2)
				if (jexc != 0) {
					return 0
				}
			}
			return l_error
		}
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CategoryRequestHelper__m_viewCategory_0(this int64) int64 {
	for {
		var l_document int64 = jm_toXmlDoc_0(CategoryComponent__new_1(CategoryRequestHelper__uget_childCategoryInterface(this)))
		_ = l_document
		if (jexc != 0) {
			break
		}
		var l_xmlString int64 = XmlDocumentHelper__s_toString_1__hO(l_document)
		_ = l_xmlString
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(CategoryRequestHelper__uget_logUtil(this), l_xmlString, this, jr_literal(&jls_011a2bb7edbe, "viewCategory()"))
			if (jexc != 0) {
				break
			}
		}
		return l_xmlString
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_bbee02bcf052, "Failed to get Category")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(CategoryRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(CategoryRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_011a2bb7edbe, "viewCategory()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return l_error
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CategoryRequestHelper__m_viewCategories_0(this int64) int64 {
	for {
		var l_success int64 = jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
		_ = l_success
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(CategoryRequestHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_b49dd3fef712, "viewCategories()"))
			if (jexc != 0) {
				break
			}
		}
		return l_success
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_535d16f8349f, "Failed to view Categories table")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(CategoryRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(CategoryRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_b49dd3fef712, "viewCategories()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return l_error
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CategoryRequestHelper__m_update_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_b2dbc3f385f2, "New Item Successfully added")
		_ = l_success
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(CategoryRequestHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_50014ca3a348, "update()"))
			if (jexc != 0) {
				break
			}
		}
		return l_success
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_890c5e8153fd, "Failed to add Item")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(CategoryRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(CategoryRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_50014ca3a348, "update()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return l_error
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_ac7326fd75cb int64 = 0
var jls_536e5a433e1e int64 = 0
var jls_2b3ef5a9487a int64 = 0
var jls_70dec1119811 int64 = 0
var jls_ac7cd36b37c5 int64 = 0
var jls_52d5a536bb50 int64 = 0
var jls_cbd529850c0b int64 = 0
var jls_64c9f397f0a6 int64 = 0
var jls_8b7c7c500435 int64 = 0
var jls_50836c5bb042 int64 = 0
var jls_aa88c5290177 int64 = 0
var jls_aa15dcbfb86f int64 = 0
var jls_2b817252fa95 int64 = 0
var jls_95ab7741fea7 int64 = 0
var jls_5092420e388b int64 = 0
var jls_901ca4a2cb2a int64 = 0
var jls_096090baca91 int64 = 0
var jls_8559c6efc0b3 int64 = 0
var jls_cabc1a5ff0f3 int64 = 0
var jls_011a2bb7edbe int64 = 0
var jls_bbee02bcf052 int64 = 0
var jls_b49dd3fef712 int64 = 0
var jls_535d16f8349f int64 = 0
var jls_b2dbc3f385f2 int64 = 0
var jls_50014ca3a348 int64 = 0
var jls_890c5e8153fd int64 = 0

