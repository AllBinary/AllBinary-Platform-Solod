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
// jpackage views.admin.inventory.download
// jclass AddFileValidationView extends DownloadableInventoryItemView implements ValidationComponentInterface
// jfield AddFileValidationView logUtil basicItemData
var AddFileValidationView__sinit int64 = 0
var AddFileValidationView__sv_ADDPRODUCT int64 = 0
func AddFileValidationView__sget_ADDPRODUCT() int64 {
	AddFileValidationView__clinit()
	return AddFileValidationView__sv_ADDPRODUCT
	return 0
}
func AddFileValidationView__sset_ADDPRODUCT(v int64) int64 {
	AddFileValidationView__clinit()
	AddFileValidationView__sv_ADDPRODUCT = v
	return v
	return 0
}
var AddFileValidationView__sv_ADDANOTHERDOWNLOADABLE int64 = 0
func AddFileValidationView__sget_ADDANOTHERDOWNLOADABLE() int64 {
	AddFileValidationView__clinit()
	return AddFileValidationView__sv_ADDANOTHERDOWNLOADABLE
	return 0
}
func AddFileValidationView__sset_ADDANOTHERDOWNLOADABLE(v int64) int64 {
	AddFileValidationView__clinit()
	AddFileValidationView__sv_ADDANOTHERDOWNLOADABLE = v
	return v
	return 0
}
func AddFileValidationView__clinit() int64 {
	if (AddFileValidationView__sinit != 0) {
		return 0
	}
	AddFileValidationView__sinit = 1
	DownloadableInventoryItemView__clinit()
	AddFileValidationView__sv_ADDPRODUCT = jr_literal(&jls_e117b8dc84ba, "Finish")
	AddFileValidationView__sv_ADDANOTHERDOWNLOADABLE = jr_literal(&jls_e312a6992253, "Add Another")
	return 0
	return 0
}
func AddFileValidationView__initFields(this int64) int64 {
	AddFileValidationView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	AddFileValidationView__uset_basicItemData(this, BasicItemData__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AddFileValidationView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	DownloadableInventoryItemView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	AddFileValidationView__initFields(this)
	return 0
	return 0
}
func AddFileValidationView__new_1(p_transformInfoInterface int64) int64 {
	AddFileValidationView__clinit()
	var this int64 = jnew(jcid_AddFileValidationView, jsize_AddFileValidationView)
	_ = this
	AddFileValidationView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AddFileValidationView__m_isValid_0(this int64) int64 {
	for {
		var l_command int64 = jm_get_1__hS(jm_getRequestHashMap_0(this), GLOBALS2__sget_ADMINCOMMAND())
		_ = l_command
		if (jexc != 0) {
			break
		}
		if jt(jb((jt(jm_isEmpty_1__hS(StringValidationUtil__s_getInstance_0(), l_command)) || jt((jb((jt(jb((jm_compareTo_1__hS(l_command, AddFileValidationView__sget_ADDPRODUCT()) != 0))) && jt(jb((jm_compareTo_1__hS(l_command, AddFileValidationView__uget_ADDANOTHERDOWNLOADABLE(this)) != 0)))))))))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(AddFileValidationView__uget_logUtil(this), jr_concat(jr_literal(&jls_7296143b73cc, "Invalid AdminCommand="), l_command), this, jgetf_IS_VALID(AddFileValidationView__uget_commonStrings(this)))
				if (jexc != 0) {
					break
				}
			}
			return 0
		}
		for {
			var l_inventoryEntity int64 = jm_getInventoryEntityInstance_0(InventoryEntityFactory__s_getInstance_0())
			_ = l_inventoryEntity
			if (jexc != 0) {
				break
			}
			AddFileValidationView__uset_itemInterface(this, jm_getItem_1__hU(l_inventoryEntity, AddFileValidationView__uget_id(this)))
			if (jexc != 0) {
				break
			}
			break
		}
		if ((jexc != 0) && (jr_catch(jcid_MoneyException))) {
			var l_e int64 = jexc
			_ = l_e
			jexc = 0
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_put_4__hSOSU(AddFileValidationView__uget_logUtil(this), jr_literal(&jls_96f2f12eb471, "Existing Item With MoneyException"), this, jgetf_IS_VALID(AddFileValidationView__uget_commonStrings(this)), l_e)
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			break
		}
		if jt(jb((AddFileValidationView__uget_itemInterface(this) == 0))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(AddFileValidationView__uget_logUtil(this), jr_literal(&jls_7e2f567d6cfd, "Item Does Not Exist"), this, jgetf_IS_VALID(AddFileValidationView__uget_commonStrings(this)))
				if (jexc != 0) {
					break
				}
			}
			return 0
		}
		if jt(jb((jm_isValid_0(BasicItemValidation__new_1(AddFileValidationView__uget_itemInterface(this))) == 0))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(AddFileValidationView__uget_logUtil(this), jr_literal(&jls_0e725042f0b9, "BasicItem is not valid"), this, jgetf_IS_VALID(AddFileValidationView__uget_commonStrings(this)))
				if (jexc != 0) {
					break
				}
			}
			return 0
		}
		var l_storeFrontInterface int64 = StoreFrontFactory__s_getInstance_1__hS(jm_getStoreName_0(jm_getWeblisketSession_0(this)))
		_ = l_storeFrontInterface
		if (jexc != 0) {
			break
		}
		var l_fullCategory int64 = jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), URLGLOBALS__s_getWebappPath_0()), jm_getCurrentHostNamePath_0(l_storeFrontInterface)), jm_getCategory_0(AddFileValidationView__uget_itemInterface(this))))
		_ = l_fullCategory
		if (jexc != 0) {
			break
		}
		var l_categoryFile int64 = AbFile__s_createAbFile_1__hS(l_fullCategory)
		_ = l_categoryFile
		if (jexc != 0) {
			break
		}
		if jt(jnot(jm_isDirectory_0(l_categoryFile))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(AddFileValidationView__uget_logUtil(this), jr_concat(jr_literal(&jls_7afbe06a82d5, "Category Does Not Exist: "), l_fullCategory), this, jgetf_IS_VALID(AddFileValidationView__uget_commonStrings(this)))
				if (jexc != 0) {
					break
				}
			}
			return 0
		}
		var l_downloadableFileObject int64 = jm_get_1__hU(jm_getRequestHashMap_0(this), DownloadItemData__sget_FILE())
		_ = l_downloadableFileObject
		if (jexc != 0) {
			break
		}
		if jt(jm_isValid_1__hO(HttpFileUploadUtil__s_getInstance_0(), l_downloadableFileObject)) {
			var l_fileItem int64 = l_downloadableFileObject
			_ = l_fileItem
			var l_fileName int64 = jm_getName_0(l_fileItem)
			_ = l_fileName
			if (jexc != 0) {
				break
			}
			var l_size int64 = jm_getSize_0(l_fileItem)
			_ = l_size
			if (jexc != 0) {
				break
			}
			HttpFileUploadUtil__s_log_1__hO(l_fileItem)
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_isValid_2__hSL(this, l_fileName, l_size) == 0))) {
				return 0
			} else {
				jm_processFile_1__hO(this, l_fileItem)
				if (jexc != 0) {
					break
				}
				jm_put_2__hSS(jm_getRequestHashMap_0(this), DownloadItemData__sget_SIZE(), jr_strOfLong(l_size))
				if (jexc != 0) {
					break
				}
			}
		} else {
			jm_remove_1__hU(jm_getRequestHashMap_0(this), DownloadItemData__sget_FILE())
			if (jexc != 0) {
				break
			}
		}
		var l_licenseFileObject int64 = jm_get_1__hS(jm_getRequestHashMap_0(this), DownloadItemData__sget_LICENSE_FILE())
		_ = l_licenseFileObject
		if (jexc != 0) {
			break
		}
		if jt(jm_isValid_1__hO(HttpFileUploadUtil__s_getInstance_0(), l_licenseFileObject)) {
			var l_fileItem int64 = l_licenseFileObject
			_ = l_fileItem
			var l_fileName int64 = jm_getName_0(l_fileItem)
			_ = l_fileName
			if (jexc != 0) {
				break
			}
			var l_size int64 = jm_getSize_0(l_fileItem)
			_ = l_size
			if (jexc != 0) {
				break
			}
			HttpFileUploadUtil__s_log_1__hO(l_fileItem)
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_isValid_2__hSL(this, l_fileName, l_size) == 0))) {
			} else {
				jm_processFile_1__hO(this, l_fileItem)
				if (jexc != 0) {
					break
				}
			}
		} else {
			jm_remove_1__hS(jm_getRequestHashMap_0(this), DownloadItemData__sget_LICENSE_FILE())
			if (jexc != 0) {
				break
			}
		}
		var l_extraFilesObject int64 = jm_get_1__hS(jm_getRequestHashMap_0(this), DownloadItemData__sget_EXTRA_FILES())
		_ = l_extraFilesObject
		if (jexc != 0) {
			break
		}
		if jt(jm_isValid_1__hO(HttpFileUploadUtil__s_getInstance_0(), l_extraFilesObject)) {
			var l_fileItem int64 = l_extraFilesObject
			_ = l_fileItem
			var l_fileName int64 = jm_getName_0(l_fileItem)
			_ = l_fileName
			if (jexc != 0) {
				break
			}
			var l_size int64 = jm_getSize_0(l_fileItem)
			_ = l_size
			if (jexc != 0) {
				break
			}
			HttpFileUploadUtil__s_log_1__hO(l_fileItem)
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_isValid_2__hSL(this, l_fileName, l_size) == 0))) {
			} else {
				jm_processFile_1__hO(this, l_fileItem)
				if (jexc != 0) {
					break
				}
				jm_unzip_1__hO(this, l_fileItem)
				if (jexc != 0) {
					break
				}
			}
		} else {
			jm_remove_1__hS(jm_getRequestHashMap_0(this), DownloadItemData__sget_EXTRA_FILES())
			if (jexc != 0) {
				break
			}
		}
		var l_hashMap int64 = jm_getRequestHashMap_0(this)
		_ = l_hashMap
		if (jexc != 0) {
			break
		}
		jm_put_2__hSS(l_hashMap, jgetf_ID(AddFileValidationView__uget_basicItemData(this)), jm_getId_0(AddFileValidationView__uget_itemInterface(this)))
		if (jexc != 0) {
			break
		}
		var l_licenseObject int64 = jm_get_1__hS(l_hashMap, DownloadItemData__sget_LICENSE_FILE())
		_ = l_licenseObject
		if (jexc != 0) {
			break
		}
		if jt(jb((l_licenseObject != 0))) {
			jm_put_2__hSS(l_hashMap, DownloadItemData__sget_LICENSE_FILE(), jm_getName_0((l_licenseObject)))
			if (jexc != 0) {
				break
			}
		} else {
			jm_put_2__hSS(l_hashMap, DownloadItemData__sget_LICENSE_FILE(), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
			if (jexc != 0) {
				break
			}
		}
		var l_fileObject int64 = jm_get_1__hU(l_hashMap, DownloadItemData__sget_FILE())
		_ = l_fileObject
		if (jexc != 0) {
			break
		}
		if jt(jb((l_fileObject != 0))) {
			jm_put_2__hUS(l_hashMap, DownloadItemData__sget_FILE(), jm_getName_0((l_fileObject)))
			if (jexc != 0) {
				break
			}
		} else {
			jm_put_2__hUS(l_hashMap, DownloadItemData__sget_FILE(), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
			if (jexc != 0) {
				break
			}
		}
		AddFileValidationView__uset_downloadableItem(this, DownloadableItem__new_1(l_hashMap))
		if (jexc != 0) {
			break
		}
		var l_downloadableItemValidation int64 = DownloadableItemValidation__new_1(AddFileValidationView__uget_downloadableItem(this))
		_ = l_downloadableItemValidation
		if (jexc != 0) {
			break
		}
		if jt(jb((jm_isValid_0(l_downloadableItemValidation) == 0))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(AddFileValidationView__uget_logUtil(this), jr_literal(&jls_042e1e819043, "DownloadableItem is not valid"), this, jgetf_IS_VALID(AddFileValidationView__uget_commonStrings(this)))
				if (jexc != 0) {
					break
				}
			}
			return 0
		}
		return 1
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AddFileValidationView__uget_logUtil(this), jr_literal(&jls_595001ed5a28, "Exception in validation"), this, jgetf_IS_VALID(AddFileValidationView__uget_commonStrings(this)), l_e)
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
func AddFileValidationView__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func AddFileValidationView__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func AddFileValidationView__m_validationInfo_0(this int64) int64 {
	for {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		var l_command int64 = jm_get_1__hS(jm_getRequestHashMap_0(this), GLOBALS2__sget_ADMINCOMMAND())
		_ = l_command
		if (jexc != 0) {
			break
		}
		if jt(jb((jt(jm_isEmpty_1__hS(StringValidationUtil__s_getInstance_0(), l_command)) || jt((jb((jt(jb((jm_compareTo_1__hS(l_command, AddFileValidationView__sget_ADDPRODUCT()) != 0))) && jt(jb((jm_compareTo_1__hS(l_command, AddFileValidationView__uget_ADDANOTHERDOWNLOADABLE(this)) != 0)))))))))) {
			return jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
		}
		if jt(jb((AddFileValidationView__uget_itemInterface(this) == 0))) {
			var l_ITEM_NOT_FOUND int64 = jr_literal(&jls_7e2f567d6cfd, "Item Does Not Exist")
			_ = l_ITEM_NOT_FOUND
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(AddFileValidationView__uget_logUtil(this), l_ITEM_NOT_FOUND, this, jr_literal(&jls_e90de8618f5a, "validationInfo()"))
				if (jexc != 0) {
					break
				}
			}
			return l_ITEM_NOT_FOUND
		}
		var l_basicItemValidation int64 = BasicItemValidation__new_1(AddFileValidationView__uget_itemInterface(this))
		_ = l_basicItemValidation
		if (jexc != 0) {
			break
		}
		if jt(jb((jm_isValid_0(l_basicItemValidation) == 0))) {
			jm_append_1__hU(l_stringBuffer, jm_validationInfo_0(l_basicItemValidation))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_679476d5723c, "<br/>"))
			if (jexc != 0) {
				break
			}
		}
		var l_storeFrontInterface int64 = StoreFrontFactory__s_getInstance_1__hS(jm_getStoreName_0(jm_getWeblisketSession_0(this)))
		_ = l_storeFrontInterface
		if (jexc != 0) {
			break
		}
		var l_fullCategory int64 = jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), URLGLOBALS__s_getWebappPath_0()), jm_getCurrentHostNamePath_0(l_storeFrontInterface)), jm_getCategory_0(AddFileValidationView__uget_itemInterface(this))))
		_ = l_fullCategory
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(AddFileValidationView__uget_logUtil(this), jr_concat(jr_literal(&jls_baac577a97ac, "Category: "), l_fullCategory), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"))
			if (jexc != 0) {
				break
			}
		}
		var l_categoryFile int64 = AbFile__s_createAbFile_1__hS(l_fullCategory)
		_ = l_categoryFile
		if (jexc != 0) {
			break
		}
		if jt(jnot(jm_isDirectory_0(l_categoryFile))) {
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_faa498d20cf6, "Category "))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_getCategory_0(AddFileValidationView__uget_itemInterface(this)))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_e085a320c2c6, " does not exist."))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_2cb5532ce722, "<br />"))
			if (jexc != 0) {
				break
			}
		}
		var l_downloadableFileObject int64 = jm_get_1__hU(jm_getRequestHashMap_0(this), DownloadItemData__sget_FILE())
		_ = l_downloadableFileObject
		if (jexc != 0) {
			break
		}
		if jt(jm_isValid_1__hO(HttpFileUploadUtil__s_getInstance_0(), l_downloadableFileObject)) {
			var l_fileItem int64 = l_downloadableFileObject
			_ = l_fileItem
			var l_fileName int64 = jm_getName_0(l_fileItem)
			_ = l_fileName
			if (jexc != 0) {
				break
			}
			var l_size int64 = jm_getSize_0(l_fileItem)
			_ = l_size
			if (jexc != 0) {
				break
			}
			jm_validationInfo_3__hOSL(this, l_stringBuffer, l_fileName, l_size)
			if (jexc != 0) {
				break
			}
		} else {
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_ecded64289e4, "Download File Missing"))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_679476d5723c, "<br/>"))
			if (jexc != 0) {
				break
			}
		}
		var l_licenseFileObject int64 = jm_get_1__hS(jm_getRequestHashMap_0(this), DownloadItemData__sget_LICENSE_FILE())
		_ = l_licenseFileObject
		if (jexc != 0) {
			break
		}
		if jt(jm_isValid_1__hO(HttpFileUploadUtil__s_getInstance_0(), l_licenseFileObject)) {
			var l_fileItem int64 = l_licenseFileObject
			_ = l_fileItem
			var l_fileName int64 = jm_getName_0(l_fileItem)
			_ = l_fileName
			if (jexc != 0) {
				break
			}
			var l_size int64 = jm_getSize_0(l_fileItem)
			_ = l_size
			if (jexc != 0) {
				break
			}
			jm_validationInfo_3__hOSL(this, l_stringBuffer, l_fileName, l_size)
			if (jexc != 0) {
				break
			}
		} else {
		}
		var l_extraFilesObject int64 = jm_get_1__hS(jm_getRequestHashMap_0(this), DownloadItemData__sget_EXTRA_FILES())
		_ = l_extraFilesObject
		if (jexc != 0) {
			break
		}
		if jt(jm_isValid_1__hO(HttpFileUploadUtil__s_getInstance_0(), l_extraFilesObject)) {
			var l_fileItem int64 = l_extraFilesObject
			_ = l_fileItem
			var l_fileName int64 = jm_getName_0(l_fileItem)
			_ = l_fileName
			if (jexc != 0) {
				break
			}
			var l_size int64 = jm_getSize_0(l_fileItem)
			_ = l_size
			if (jexc != 0) {
				break
			}
			jm_validationInfo_3__hOSL(this, l_stringBuffer, l_fileName, l_size)
			if (jexc != 0) {
				break
			}
		} else {
		}
		if jt(jb((AddFileValidationView__uget_downloadableItem(this) != 0))) {
			var l_downloadableItemValidation int64 = DownloadableItemValidation__new_1(AddFileValidationView__uget_downloadableItem(this))
			_ = l_downloadableItemValidation
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_isValid_0(l_downloadableItemValidation) == 0))) {
				var l_log int64 = jm_validationInfo_0(l_downloadableItemValidation)
				_ = l_log
				if (jexc != 0) {
					break
				}
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
					jm_putF_3__hSOS(AddFileValidationView__uget_logUtil(this), l_log, this, jgetf_IS_VALID(AddFileValidationView__uget_commonStrings(this)))
					if (jexc != 0) {
						break
					}
				}
				jm_append_1__hS(l_stringBuffer, l_log)
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_679476d5723c, "<br/>"))
				if (jexc != 0) {
					break
				}
			}
		}
		return jm_toString_0(l_stringBuffer)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AddFileValidationView__uget_logUtil(this), jr_literal(&jls_326bcf2ce63a, "Failed to generate validation error info"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return jr_literal(&jls_cdc5e5a235ba, "Error Getting Validation Info")
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AddFileValidationView__m_isValid_2__pSL(this int64, p_fileName int64, p_size int64) int64 {
	var l_fileName int64 = p_fileName
	_ = l_fileName
	var l_size int64 = p_size
	_ = l_size
	var l_fileData int64 = FileData__s_getInstance_0()
	_ = l_fileData
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_size > jgetf_MINDOWNLOADABLEFILESIZE(l_fileData)))) {
		if jt(jb((l_size < jgetf_MAXDOWNLOADABLEFILESIZE(l_fileData)))) {
			if jt(jnot(jm_isValidRequired_3__hSII(StringValidationUtil__s_getInstance_0(), l_fileName, jgetf_MINLEN(l_fileData), jgetf_MAXLEN(l_fileData)))) {
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
					var l_stringBuffer int64 = StringMaker__new_0()
					_ = l_stringBuffer
					if (jexc != 0) {
						return 0
					}
					jm_append_1__hS(l_stringBuffer, jr_literal(&jls_4a0e018814f5, "File name is not valid: "))
					if (jexc != 0) {
						return 0
					}
					jm_append_1__hS(l_stringBuffer, l_fileName)
					if (jexc != 0) {
						return 0
					}
					jm_putF_3__hSOS(AddFileValidationView__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_IS_VALID(AddFileValidationView__uget_commonStrings(this)))
					if (jexc != 0) {
						return 0
					}
				}
				return 0
			} else {
			}
		} else {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				var l_stringBuffer int64 = StringMaker__new_0()
				_ = l_stringBuffer
				if (jexc != 0) {
					return 0
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_6f5250c7b676, "File Size To Large: "))
				if (jexc != 0) {
					return 0
				}
				jm_appendlong_1__hL(l_stringBuffer, l_size)
				if (jexc != 0) {
					return 0
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_536e5a433e1e, ">"))
				if (jexc != 0) {
					return 0
				}
				jm_appendint_1__hI(l_stringBuffer, jgetf_MAXDOWNLOADABLEFILESIZE(l_fileData))
				if (jexc != 0) {
					return 0
				}
				jm_putF_3__hSOS(AddFileValidationView__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_IS_VALID(AddFileValidationView__uget_commonStrings(this)))
				if (jexc != 0) {
					return 0
				}
			}
			return 0
		}
	} else {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_0849bffd98c3, "File Size To Small: "))
			if (jexc != 0) {
				return 0
			}
			jm_appendlong_1__hL(l_stringBuffer, l_size)
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_536e5a433e1e, ">"))
			if (jexc != 0) {
				return 0
			}
			jm_appendint_1__hI(l_stringBuffer, jgetf_MINDOWNLOADABLEFILESIZE(l_fileData))
			if (jexc != 0) {
				return 0
			}
			jm_putF_3__hSOS(AddFileValidationView__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_IS_VALID(AddFileValidationView__uget_commonStrings(this)))
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	return 1
	return 0
	return 0
}
func AddFileValidationView__m_validationInfo_3__pOSL(this int64, p_stringBuffer int64, p_fileName int64, p_size int64) int64 {
	var l_stringBuffer int64 = p_stringBuffer
	_ = l_stringBuffer
	var l_fileName int64 = p_fileName
	_ = l_fileName
	var l_size int64 = p_size
	_ = l_size
	var l_fileData int64 = FileData__s_getInstance_0()
	_ = l_fileData
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_size > jgetf_MINDOWNLOADABLEFILESIZE(l_fileData)))) {
		if jt(jb((l_size < jgetf_MAXDOWNLOADABLEFILESIZE(l_fileData)))) {
			if jt(jnot(jm_isValidRequired_3__hSII(StringValidationUtil__s_getInstance_0(), l_fileName, jgetf_MINLEN(l_fileData), jgetf_MAXLEN(l_fileData)))) {
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_94b3e18dca91, "File Name must be more than "))
				if (jexc != 0) {
					return 0
				}
				jm_appendint_1__hI(l_stringBuffer, jgetf_MINLEN(l_fileData))
				if (jexc != 0) {
					return 0
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_15c92a4caf9b, " and less than "))
				if (jexc != 0) {
					return 0
				}
				jm_appendint_1__hI(l_stringBuffer, jgetf_MAXLEN(l_fileData))
				if (jexc != 0) {
					return 0
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_5f2de77b0380, " characters in length: "))
				if (jexc != 0) {
					return 0
				}
				jm_append_1__hS(l_stringBuffer, l_fileName)
				if (jexc != 0) {
					return 0
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_679476d5723c, "<br/>"))
				if (jexc != 0) {
					return 0
				}
			} else {
			}
		} else {
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_9d3175487792, "File Is Not The Right Size. "))
			if (jexc != 0) {
				return 0
			}
			jm_appendint_1__hI(l_stringBuffer, jgetf_MINDOWNLOADABLEFILESIZE(l_fileData))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_febdbfe2e876, "< >"))
			if (jexc != 0) {
				return 0
			}
			jm_appendint_1__hI(l_stringBuffer, jgetf_MAXDOWNLOADABLEFILESIZE(l_fileData))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_679476d5723c, "<br/>"))
			if (jexc != 0) {
				return 0
			}
		}
	}
	return 0
	return 0
}
func AddFileValidationView__m_getTransformInfoInterface_0(this int64) int64 {
	return DownloadableInventoryItemView__m_getTransformInfoInterface_0(this)
	return 0
	return 0
}
var jls_e117b8dc84ba int64 = 0
var jls_e312a6992253 int64 = 0
var jls_7296143b73cc int64 = 0
var jls_96f2f12eb471 int64 = 0
var jls_7e2f567d6cfd int64 = 0
var jls_0e725042f0b9 int64 = 0
var jls_7afbe06a82d5 int64 = 0
var jls_042e1e819043 int64 = 0
var jls_595001ed5a28 int64 = 0
var jls_e90de8618f5a int64 = 0
var jls_679476d5723c int64 = 0
var jls_baac577a97ac int64 = 0
var jls_faa498d20cf6 int64 = 0
var jls_e085a320c2c6 int64 = 0
var jls_2cb5532ce722 int64 = 0
var jls_ecded64289e4 int64 = 0
var jls_326bcf2ce63a int64 = 0
var jls_cdc5e5a235ba int64 = 0
var jls_4a0e018814f5 int64 = 0
var jls_6f5250c7b676 int64 = 0
var jls_536e5a433e1e int64 = 0
var jls_0849bffd98c3 int64 = 0
var jls_94b3e18dca91 int64 = 0
var jls_15c92a4caf9b int64 = 0
var jls_5f2de77b0380 int64 = 0
var jls_9d3175487792 int64 = 0
var jls_febdbfe2e876 int64 = 0

