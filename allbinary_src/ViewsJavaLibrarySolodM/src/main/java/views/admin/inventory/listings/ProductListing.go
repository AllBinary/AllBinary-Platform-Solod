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
// jpackage views.admin.inventory.listings
// jclass ProductListing extends Object implements ProductListingInterface
// jfield ProductListing logUtil directory basicItemData storeFronts staticPages inventory searchRequest INVENTORY
var ProductListing__sinit int64 = 0
func ProductListing__clinit() int64 {
	if (ProductListing__sinit != 0) {
		return 0
	}
	ProductListing__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func ProductListing__initFields(this int64) int64 {
	ProductListing__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	ProductListing__uset_directory(this, Directory__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	ProductListing__uset_basicItemData(this, BasicItemData__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	ProductListing__uset_INVENTORY(this, jr_literal(&jls_10a3ee6180ef, ".InventoryView"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ProductListing__init_1(this int64, p_searchRequest int64) int64 {
	var l_searchRequest int64 = p_searchRequest
	_ = l_searchRequest
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ProductListing__initFields(this)
	ProductListing__uset_searchRequest(this, l_searchRequest)
	ProductListing__uset_storeFronts(this, StoreFrontsEntity__new_0())
	if (jexc != 0) {
		return 0
	}
	ProductListing__uset_staticPages(this, StaticPagesEntity__new_0())
	if (jexc != 0) {
		return 0
	}
	ProductListing__uset_inventory(this, InventoryEntity__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ProductListing__new_1(p_searchRequest int64) int64 {
	ProductListing__clinit()
	var this int64 = jnew(jcid_ProductListing, jsize_ProductListing)
	_ = this
	ProductListing__init_1(this, p_searchRequest)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ProductListing__m_getHashSet_1__pO(this int64, p_storeFront int64) int64 {
	var l_storeFront int64 = p_storeFront
	_ = l_storeFront
	var l_inventoryColumnUtil int64 = InventoryColumnUtil__s_getInstance_0()
	_ = l_inventoryColumnUtil
	if (jexc != 0) {
		return 0
	}
	var l_keywords int64 = jm_getColumnWhereLike_3__hOSS(l_inventoryColumnUtil, ProductListing__uget_inventory(this), jm_getCategoryPath_0(l_storeFront), jgetf_KEYWORDS(ProductListing__uget_basicItemData(this)))
	_ = l_keywords
	if (jexc != 0) {
		return 0
	}
	var l_subStoreVector int64 = jm_getSubStores_0(l_storeFront)
	_ = l_subStoreVector
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_subStoreVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N79390 bool = true
		_ = jfirst_N79390
		for {
			if (!jfirst_N79390) {
				l_index = ji((l_index + 1))
			}
			jfirst_N79390 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_subStore int64 = jm_get_1__hI(l_subStoreVector, l_index)
			_ = l_subStore
			if (jexc != 0) {
				break
			}
			var l_substoreKeywords int64 = jm_getColumnWhereLike_3__hOSU(l_inventoryColumnUtil, ProductListing__uget_inventory(this), jr_concat(jgetf_SEPARATOR(AbPathData__s_getInstance_0()), l_subStore), jgetf_CATEGORY(ProductListing__uget_basicItemData(this)))
			_ = l_substoreKeywords
			if (jexc != 0) {
				break
			}
			jm_addAllList_1__hO(l_keywords, l_substoreKeywords)
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	var l_uniqueTokens int64 = UniqueTokens__new_0()
	_ = l_uniqueTokens
	if (jexc != 0) {
		return 0
	}
	var l_keywordHashSet int64 = jm_getWhithoutDashesAndSkipNumberOnlyTokens_1__hO(l_uniqueTokens, l_keywords)
	_ = l_keywordHashSet
	if (jexc != 0) {
		return 0
	}
	return l_keywordHashSet
	return 0
	return 0
}
func ProductListing__m_savePage_2__pSS(this int64, p_file int64, p_data int64) int64 {
	var l_file int64 = p_file
	_ = l_file
	var l_data int64 = p_data
	_ = l_data
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_STATICPAGEGENERATIONLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(ProductListing__uget_logUtil(this), jr_concat(jr_literal(&jls_7b4dad7693a7, "Creating File: "), l_file), this, jr_literal(&jls_c80da765f0a4, "generateAll()"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_newFile int64 = AbFile__s_createAbFile_1__hS(l_file)
	_ = l_newFile
	if (jexc != 0) {
		return 0
	}
	if jt(jm_exists_0(l_newFile)) {
		jm_delete_0(l_newFile)
		if (jexc != 0) {
			return 0
		}
	}
	jm_createNewFile_0(l_newFile)
	if (jexc != 0) {
		return 0
	}
	if jt(jm_exists_0(l_newFile)) {
		var l_idOutData int64 = jm_getInstanceForAbFile_1__hO(DataOutputStreamFactory__s_getInstance_0(), l_newFile)
		_ = l_idOutData
		if (jexc != 0) {
			return 0
		}
		jm_writeBytes_1__hS(l_idOutData, l_data)
		if (jexc != 0) {
			return 0
		}
		jm_flush_0(l_idOutData)
		if (jexc != 0) {
			return 0
		}
		jm_close_1__hO(StreamUtil__s_getInstance_0(), l_idOutData)
		if (jexc != 0) {
			return 0
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_STATICPAGEGENERATIONLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(ProductListing__uget_logUtil(this), jr_concat(jr_literal(&jls_68f2aeef5da3, "Wrote Total Bytes: "), jr_strOfLong(jm_length_0(l_newFile))), this, jr_literal(&jls_c80da765f0a4, "generateAll()"))
			if (jexc != 0) {
				return 0
			}
		}
	} else {
		jthrow(Exception__new_1(jr_concat(jr_literal(&jls_c277f5909a93, "Could Not Create: "), l_file)))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func ProductListing__m_create_4__pSOOO(this int64, p_keywordData int64, p_keywordFilenameHashMap int64, p_vector int64, p_staticPath int64) int64 {
	var l_keywordData int64 = p_keywordData
	_ = l_keywordData
	var l_keywordFilenameHashMap int64 = p_keywordFilenameHashMap
	_ = l_keywordFilenameHashMap
	var l_vector int64 = p_vector
	_ = l_vector
	var l_staticPath int64 = p_staticPath
	_ = l_staticPath
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	var l_hashMap int64 = SpecialCharacterUtil__s_getHashMap_0()
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jgetf_SPACE(CommonSeps__s_getInstance_0()), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	var l_pageName int64 = jm_all_1__hS(Replace__new_1(l_hashMap), l_keywordData)
	_ = l_pageName
	if (jexc != 0) {
		return 0
	}
	var l_searchParams int64 = jm_getParams_0(ProductListing__uget_searchRequest(this))
	_ = l_searchParams
	if (jexc != 0) {
		return 0
	}
	jm_add_2__hSS(l_searchParams, jgetf_KEYWORDS(ProductListing__uget_basicItemData(this)), l_keywordData)
	if (jexc != 0) {
		return 0
	}
	jm_setStartPage_1__hS(l_searchParams, jgetf_ZERO(CommonPhoneStrings__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_setParams_1__hO(ProductListing__uget_searchRequest(this), l_searchParams)
	if (jexc != 0) {
		return 0
	}
	jm_setFileBaseName_1__hS(ProductListing__uget_searchRequest(this), l_pageName)
	if (jexc != 0) {
		return 0
	}
	var l_abeClientInformation int64 = ServiceClientInformationInterfaceFactory__s_getInstance_0()
	_ = l_abeClientInformation
	if (jexc != 0) {
		return 0
	}
	var l_inventorySearchUtil int64 = InventorySearchUtil__s_getInstance_0()
	_ = l_inventorySearchUtil
	if (jexc != 0) {
		return 0
	}
	var l_productListingPages int64 = jm_search_3__hOOO(l_inventorySearchUtil, l_abeClientInformation, ProductListing__uget_searchRequest(this), l_vector)
	_ = l_productListingPages
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N81118 bool = true
		_ = jfirst_N81118
		for {
			if (!jfirst_N81118) {
				l_index = ji((l_index + 1))
			}
			jfirst_N81118 = false
			if (!jt(jb((l_index < jr_alen(l_productListingPages))))) {
				break
			}
			if jt(jb((jr_aget(l_productListingPages, l_index) == 0))) {
				break
			}
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_STATICPAGEGENERATIONLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(ProductListing__uget_logUtil(this), jr_concat(jr_literal(&jls_dc49f218d20e, "Saving Listing: "), jr_strOfLong(l_index)), this, jr_literal(&jls_c80da765f0a4, "generateAll()"))
				if (jexc != 0) {
					break
				}
			}
			var l_indexStr int64 = jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
			_ = l_indexStr
			if (jexc != 0) {
				break
			}
			if jt(jb((l_index > 0))) {
				l_indexStr = jm_toString_0(Integer__new_1(l_index))
				if (jexc != 0) {
					break
				}
			}
			jm_put_2__hSS(l_keywordFilenameHashMap, l_keywordData, jr_concat(l_pageName, l_indexStr))
			if (jexc != 0) {
				break
			}
			jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_toString_0(l_staticPath))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, l_pageName)
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, l_indexStr)
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jgetf_EXTENSION_SEP(AbPathData__s_getInstance_0()))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jgetf_DEFAULT(InputOutputTypeData__s_getInstance_0()))
			if (jexc != 0) {
				break
			}
			var l_file int64 = jm_toString_0(l_stringBuffer)
			_ = l_file
			if (jexc != 0) {
				break
			}
			if jt(jnot(jm_create_1__hO(ProductListing__uget_directory(this), l_staticPath))) {
				jthrow(Exception__new_1(jr_concat(jr_literal(&jls_0f5d9b5697b9, "Could Not Create Directory: "), jr_strOf(l_staticPath))))
				if (jexc != 0) {
					break
				}
			}
			jm_savePage_2__hSS(this, l_file, jr_aget(l_productListingPages, l_index))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ProductListing__m_addStaticPageInfoToDatabase_2__pOO(this int64, p_storeFront int64, p_keywordFilenameHashMap int64) int64 {
	var l_storeFront int64 = p_storeFront
	_ = l_storeFront
	var l_keywordFilenameHashMap int64 = p_keywordFilenameHashMap
	_ = l_keywordFilenameHashMap
	var l_keywordHashSet int64 = jm_keySet_0(l_keywordFilenameHashMap)
	_ = l_keywordHashSet
	if (jexc != 0) {
		return 0
	}
	var l_keywordArray int64 = jm_toArray_0(l_keywordHashSet)
	_ = l_keywordArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jr_alen(l_keywordArray)
	_ = l_size
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N82201 bool = true
		_ = jfirst_N82201
		for {
			if (!jfirst_N82201) {
				l_index = ji((l_index + 1))
			}
			jfirst_N82201 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_insertVector int64 = BasicArrayListD__new_0()
			_ = l_insertVector
			if (jexc != 0) {
				break
			}
			var l_keywordData int64 = jr_aget(l_keywordArray, l_index)
			_ = l_keywordData
			if (jexc != 0) {
				break
			}
			var l_fileName int64 = jm_get_1__hS(l_keywordFilenameHashMap, l_keywordData)
			_ = l_fileName
			if (jexc != 0) {
				break
			}
			jm_add_1__hS(l_insertVector, jm_getName_0(l_storeFront))
			if (jexc != 0) {
				break
			}
			jm_add_1__hS(l_insertVector, l_keywordData)
			if (jexc != 0) {
				break
			}
			jm_add_1__hS(l_insertVector, l_fileName)
			if (jexc != 0) {
				break
			}
			jm_insert_1__hO(ProductListing__uget_staticPages(this), l_insertVector)
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ProductListing__m_generateAll_0(this int64) int64 {
	for {
		var l_storeFront int64 = jm_getStoreFront_0(ProductListing__uget_searchRequest(this))
		_ = l_storeFront
		if (jexc != 0) {
			break
		}
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, URLGLOBALS__s_getWebappPath_0())
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jm_getName_0(l_storeFront))
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jgetf_SEPARATOR(AbPathData__s_getInstance_0()))
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jm_getStaticPath_0(l_storeFront))
		if (jexc != 0) {
			break
		}
		var l_staticPath int64 = AbPath__new_2(jm_toString_0(l_stringBuffer), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
		_ = l_staticPath
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_STATICPAGEGENERATIONLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(ProductListing__uget_logUtil(this), jr_concat(jr_literal(&jls_532577c62118, "Store Static Pages Path: "), jr_strOf(l_staticPath)), this, jr_literal(&jls_c80da765f0a4, "generateAll()"))
			if (jexc != 0) {
				break
			}
		}
		var l_keywordHashSet int64 = jm_getHashSet_1__hO(this, l_storeFront)
		_ = l_keywordHashSet
		if (jexc != 0) {
			break
		}
		var l_keywordArray int64 = jm_toArray_0(l_keywordHashSet)
		_ = l_keywordArray
		if (jexc != 0) {
			break
		}
		var l_size int64 = jr_alen(l_keywordArray)
		_ = l_size
		var l_keywordFilenameHashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
		_ = l_keywordFilenameHashMap
		if (jexc != 0) {
			break
		}
		if jt(jb((l_size == 0))) {
			jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_776d8caf329f, "Products For "))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_getName_0(l_storeFront))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_baea23a65d1e, " Store Not Found"))
			if (jexc != 0) {
				break
			}
			return jm_toString_0(l_stringBuffer)
		}
		var l_inventorySearchUtil int64 = InventorySearchUtil__s_getInstance_0()
		_ = l_inventorySearchUtil
		if (jexc != 0) {
			break
		}
		var l_vector int64 = jm_getBasicItemIdColumn_1__hO(l_inventorySearchUtil, ProductListing__uget_searchRequest(this))
		_ = l_vector
		if (jexc != 0) {
			break
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N83626 bool = true
			_ = jfirst_N83626
			for {
				if (!jfirst_N83626) {
					l_index = ji((l_index + 1))
				}
				jfirst_N83626 = false
				if (!jt(jb((l_index < l_size)))) {
					break
				}
				var l_keywordData int64 = jr_aget(l_keywordArray, l_index)
				_ = l_keywordData
				if (jexc != 0) {
					break
				}
				if jt(jb((jm_length_0(l_keywordData) > 1))) {
					jm_create_4__hSOOO(this, l_keywordData, l_keywordFilenameHashMap, l_vector, l_staticPath)
					if (jexc != 0) {
						break
					}
				}
			}
		}
		if (jexc != 0) {
			break
		}
		jm_addStaticPageInfoToDatabase_2__hOO(this, l_storeFront, l_keywordFilenameHashMap)
		if (jexc != 0) {
			break
		}
		jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_eb50be76a3b4, "Static Files Generated Successfully For "))
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jm_getName_0(l_storeFront))
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_593c7ae60c44, " it used packages "))
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jm_getPackageLocation_0(l_storeFront))
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, ProductListing__uget_INVENTORY(this))
		if (jexc != 0) {
			break
		}
		return jm_toString_0(l_stringBuffer)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jthrow(l_e)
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
func ProductListing__m_generateAll_1__pS(this int64, p_storeName int64) int64 {
	var l_storeName int64 = p_storeName
	_ = l_storeName
	for {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		if jt(jb((l_storeName != 0))) {
			if jt(jb((jm_compareTo_1__hS(l_storeName, GLOBALS2__sget_GENERATEALLSTORES()) != 0))) {
				jm_setStoreFront_1__hU(ProductListing__uget_searchRequest(this), jm_getStoreFrontInterface_1__hS(ProductListing__uget_storeFronts(this), l_storeName))
				if (jexc != 0) {
					break
				}
				jm_append_1(l_stringBuffer, jr_strOf(jm_generateAll_0(this)))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_2cb5532ce722, "<br />"))
				if (jexc != 0) {
					break
				}
			} else {
				var l_storeFrontVector int64 = jm_getStoreFrontNames_0(ProductListing__uget_storeFronts(this))
				_ = l_storeFrontVector
				if (jexc != 0) {
					break
				}
				var l_size int64 = jm_size_0(l_storeFrontVector)
				_ = l_size
				if (jexc != 0) {
					break
				}
				{
					var l_index int64 = 0
					_ = l_index
					var jfirst_N84425 bool = true
					_ = jfirst_N84425
					for {
						if (!jfirst_N84425) {
							l_index = ji((l_index + 1))
						}
						jfirst_N84425 = false
						if (!jt(jb((l_index < l_size)))) {
							break
						}
						l_storeName = jm_get_1__hI(l_storeFrontVector, l_index)
						if (jexc != 0) {
							break
						}
						jm_setStoreFront_1__hU(ProductListing__uget_searchRequest(this), jm_getStoreFrontInterface_1__hS(ProductListing__uget_storeFronts(this), l_storeName))
						if (jexc != 0) {
							break
						}
						jm_append_1(l_stringBuffer, jr_strOf(jm_generateAll_0(this)))
						if (jexc != 0) {
							break
						}
						jm_append_1__hS(l_stringBuffer, jr_literal(&jls_2cb5532ce722, "<br />"))
						if (jexc != 0) {
							break
						}
					}
				}
				if (jexc != 0) {
					break
				}
			}
		} else {
			return jr_literal(&jls_02d91b1d5929, "Generation Failed No Store Specified<br/>")
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_09dd4950edc1, "All Static Pages Generated<br/>"))
		if (jexc != 0) {
			break
		}
		return jm_toString_0(l_stringBuffer)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jthrow(l_e)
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
var jls_10a3ee6180ef int64 = 0
var jls_7b4dad7693a7 int64 = 0
var jls_c80da765f0a4 int64 = 0
var jls_68f2aeef5da3 int64 = 0
var jls_c277f5909a93 int64 = 0
var jls_dc49f218d20e int64 = 0
var jls_0f5d9b5697b9 int64 = 0
var jls_532577c62118 int64 = 0
var jls_776d8caf329f int64 = 0
var jls_baea23a65d1e int64 = 0
var jls_eb50be76a3b4 int64 = 0
var jls_593c7ae60c44 int64 = 0
var jls_2cb5532ce722 int64 = 0
var jls_02d91b1d5929 int64 = 0
var jls_09dd4950edc1 int64 = 0

