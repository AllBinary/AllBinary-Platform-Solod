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
// jpackage views.admin.inventory
// jclass UpdateFileValidationView extends InventoryItemView implements ValidationComponentInterface
// jfield UpdateFileValidationView logUtil
var UpdateFileValidationView__sinit int64 = 0
var UpdateFileValidationView__sv_UPDATEPRODUCT int64 = 0
func UpdateFileValidationView__sget_UPDATEPRODUCT() int64 {
	UpdateFileValidationView__clinit()
	return UpdateFileValidationView__sv_UPDATEPRODUCT
	return 0
}
func UpdateFileValidationView__sset_UPDATEPRODUCT(v int64) int64 {
	UpdateFileValidationView__clinit()
	UpdateFileValidationView__sv_UPDATEPRODUCT = v
	return v
	return 0
}
func UpdateFileValidationView__clinit() int64 {
	if (UpdateFileValidationView__sinit != 0) {
		return 0
	}
	UpdateFileValidationView__sinit = 1
	InventoryItemView__clinit()
	UpdateFileValidationView__sv_UPDATEPRODUCT = jgetf_UPDATE(CommonStrings__s_getInstance_0())
	return 0
	return 0
}
func UpdateFileValidationView__initFields(this int64) int64 {
	UpdateFileValidationView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UpdateFileValidationView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	InventoryItemView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	UpdateFileValidationView__initFields(this)
	return 0
	return 0
}
func UpdateFileValidationView__new_1(p_transformInfoInterface int64) int64 {
	UpdateFileValidationView__clinit()
	var this int64 = jnew(jcid_UpdateFileValidationView, jsize_UpdateFileValidationView)
	_ = this
	UpdateFileValidationView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func UpdateFileValidationView__m_isValid_0(this int64) int64 {
	for {
		var l_command int64 = jm_get_1__hS(jm_getRequestHashMap_0(this), GLOBALS2__sget_ADMINCOMMAND())
		_ = l_command
		if (jexc != 0) {
			break
		}
		if jt(jb((jt(jb((l_command == 0))) || jt(jb((jm_compareTo_1__hS(l_command, UpdateFileValidationView__sget_UPDATEPRODUCT()) != 0)))))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(UpdateFileValidationView__uget_logUtil(this), jr_concat(jr_literal(&jls_7296143b73cc, "Invalid AdminCommand="), l_command), this, jgetf_IS_VALID(UpdateFileValidationView__uget_commonStrings(this)))
				if (jexc != 0) {
					break
				}
			}
			return 0
		}
		if jt(jb((jm_isValid_0(BasicItemValidation__new_1(UpdateFileValidationView__uget_itemInterface(this))) == 0))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(UpdateFileValidationView__uget_logUtil(this), jr_literal(&jls_0e725042f0b9, "BasicItem is not valid"), this, jgetf_IS_VALID(UpdateFileValidationView__uget_commonStrings(this)))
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
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, URLGLOBALS__s_getWebappPath_0())
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jm_getCurrentHostNamePath_0(l_storeFrontInterface))
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jm_getCategory_0(UpdateFileValidationView__uget_itemInterface(this)))
		if (jexc != 0) {
			break
		}
		var l_fullCategory int64 = jm_toString_0(l_stringBuffer)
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
				jm_putF_3__hSOS(UpdateFileValidationView__uget_logUtil(this), jr_concat(jr_literal(&jls_7afbe06a82d5, "Category Does Not Exist: "), l_fullCategory), this, jgetf_IS_VALID(UpdateFileValidationView__uget_commonStrings(this)))
				if (jexc != 0) {
					break
				}
			}
			return 0
		}
		var l_inventoryEntity int64 = jm_getInventoryEntityInstance_0(InventoryEntityFactory__s_getInstance_0())
		_ = l_inventoryEntity
		if (jexc != 0) {
			break
		}
		if jt(jb((jm_getItem_1__hS(l_inventoryEntity, jm_getId_0(UpdateFileValidationView__uget_itemInterface(this))) == 0))) {
			return 0
		}
		var l_anyType int64 = jm_get_1__hS(jm_getRequestHashMap_0(this), jgetf_IMAGE(UpdateFileValidationView__uget_basicItemData(this)))
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		if jt(jm_isValid_1__hO(HttpFileUploadUtil__s_getInstance_0(), l_anyType)) {
			var l_fileItem int64 = l_anyType
			_ = l_fileItem
			var l_size int64 = jm_getSize_0(l_fileItem)
			_ = l_size
			if (jexc != 0) {
				break
			}
			var l_fileName int64 = jm_getName_0(l_fileItem)
			_ = l_fileName
			if (jexc != 0) {
				break
			}
			HttpFileUploadUtil__s_log_1__hO(l_fileItem)
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_isValid_2__hSL(this, l_fileName, l_size) == 0))) {
				return 0
			}
		}
		return 1
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(UpdateFileValidationView__uget_logUtil(this), jr_literal(&jls_595001ed5a28, "Exception in validation"), this, jgetf_IS_VALID(UpdateFileValidationView__uget_commonStrings(this)), l_e)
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
func UpdateFileValidationView__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func UpdateFileValidationView__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func UpdateFileValidationView__m_validationInfo_0(this int64) int64 {
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	var l_command int64 = jm_get_1__hS(jm_getRequestHashMap_0(this), GLOBALS2__sget_ADMINCOMMAND())
	_ = l_command
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jt(jb((l_command == 0))) || jt(jb((jm_compareTo_1__hS(l_command, UpdateFileValidationView__sget_UPDATEPRODUCT()) != 0)))))) {
		return jgetf_SPACE(CommonSeps__s_getInstance_0())
	}
	jm_append_1__hU(l_stringBuffer, jm_validationInfo_0(BasicItemValidation__new_1(UpdateFileValidationView__uget_itemInterface(this))))
	if (jexc != 0) {
		return 0
	}
	var l_storeFrontInterface int64 = StoreFrontFactory__s_getInstance_1__hS(jm_getStoreName_0(jm_getWeblisketSession_0(this)))
	_ = l_storeFrontInterface
	if (jexc != 0) {
		return 0
	}
	var l_fullCategory int64 = jr_concat(jr_concat(jr_strOf(URLGLOBALS__s_getWebappPath_0()), jm_getCurrentHostNamePath_0(l_storeFrontInterface)), jm_getCategory_0(UpdateFileValidationView__uget_itemInterface(this)))
	_ = l_fullCategory
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(UpdateFileValidationView__uget_logUtil(this), jr_concat(jr_literal(&jls_baac577a97ac, "Category: "), l_fullCategory), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"))
		if (jexc != 0) {
			return 0
		}
	}
	for {
		if jt(jb((jm_getItem_1__hS(jm_getInventoryEntityInstance_0(InventoryEntityFactory__s_getInstance_0()), jm_getId_0(UpdateFileValidationView__uget_itemInterface(this))) == 0))) {
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_50d2fd0ad330, "Item does not exist.<br>"))
			if (jexc != 0) {
				break
			}
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_MoneyException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(UpdateFileValidationView__uget_logUtil(this), jr_literal(&jls_96f2f12eb471, "Existing Item With MoneyException"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"))
			if (jexc != 0) {
				return 0
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	var l_anyType int64 = jm_get_1__hS(jm_getRequestHashMap_0(this), jgetf_IMAGE(UpdateFileValidationView__uget_basicItemData(this)))
	_ = l_anyType
	if (jexc != 0) {
		return 0
	}
	if jt(jm_isValid_1__hO(HttpFileUploadUtil__s_getInstance_0(), l_anyType)) {
		var l_fileItem int64 = l_anyType
		_ = l_fileItem
		var l_size int64 = jm_getSize_0(l_fileItem)
		_ = l_size
		if (jexc != 0) {
			return 0
		}
		var l_fileName int64 = jm_getName_0(l_fileItem)
		_ = l_fileName
		if (jexc != 0) {
			return 0
		}
		var l_fileItemFieldName int64 = jm_getFieldName_0(l_fileItem)
		_ = l_fileItemFieldName
		if (jexc != 0) {
			return 0
		}
		jm_validationInfo_4__hOSSL(this, l_stringBuffer, l_fileName, l_fileItemFieldName, l_size)
		if (jexc != 0) {
			return 0
		}
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
func UpdateFileValidationView__m_isValid_2__pSL(this int64, p_fileName int64, p_size int64) int64 {
	var l_fileName int64 = p_fileName
	_ = l_fileName
	var l_size int64 = p_size
	_ = l_size
	var l_fileData int64 = FileData__s_getInstance_0()
	_ = l_fileData
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_size > jgetf_MINIMAGEFILESIZE(l_fileData)))) {
		if jt(jb((l_size < jgetf_MAXIMAGEFILESIZE(l_fileData)))) {
			if jt(jnot(jm_isValidRequired_3__hSII(StringValidationUtil__s_getInstance_0(), l_fileName, jgetf_MINLEN(l_fileData), jgetf_MAXLEN(l_fileData)))) {
				return 0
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
				jm_appendint_1__hI(l_stringBuffer, jgetf_MAXIMAGEFILESIZE(l_fileData))
				if (jexc != 0) {
					return 0
				}
				jm_putF_3__hSOS(UpdateFileValidationView__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_IS_VALID(UpdateFileValidationView__uget_commonStrings(this)))
				if (jexc != 0) {
					return 0
				}
			}
			return 0
		}
		jm_processImageFiles_0(this)
		if (jexc != 0) {
			return 0
		}
	}
	return 1
	return 0
	return 0
}
func UpdateFileValidationView__m_validationInfo_4__pOSSL(this int64, p_stringBuffer int64, p_fileName int64, p_fileItemFieldName int64, p_size int64) int64 {
	var l_stringBuffer int64 = p_stringBuffer
	_ = l_stringBuffer
	var l_fileName int64 = p_fileName
	_ = l_fileName
	var l_fileItemFieldName int64 = p_fileItemFieldName
	_ = l_fileItemFieldName
	var l_size int64 = p_size
	_ = l_size
	var l_fileData int64 = FileData__s_getInstance_0()
	_ = l_fileData
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_size > jgetf_MINIMAGEFILESIZE(l_fileData)))) {
		if jt(jb((jm_compareTo_1__hS(l_fileItemFieldName, jgetf_IMAGE(UpdateFileValidationView__uget_basicItemData(this))) == 0))) {
			if jt(jb((l_size < jgetf_MAXIMAGEFILESIZE(l_fileData)))) {
				if jt(jnot(jm_isValidRequired_3__hSII(StringValidationUtil__s_getInstance_0(), l_fileName, jgetf_MINLEN(l_fileData), jgetf_MAXLEN(l_fileData)))) {
					jm_append_1__hS(l_stringBuffer, jr_literal(&jls_a8582e95de62, "FileName must be >"))
					if (jexc != 0) {
						return 0
					}
					jm_appendint_1__hI(l_stringBuffer, jgetf_MINLEN(l_fileData))
					if (jexc != 0) {
						return 0
					}
					jm_append_1__hS(l_stringBuffer, jr_literal(&jls_7fc473b1d3ed, "and <"))
					if (jexc != 0) {
						return 0
					}
					jm_appendint_1__hI(l_stringBuffer, jgetf_MAXLEN(l_fileData))
					if (jexc != 0) {
						return 0
					}
					jm_append_1__hS(l_stringBuffer, jr_literal(&jls_2cb5532ce722, "<br />"))
					if (jexc != 0) {
						return 0
					}
				}
			} else {
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_487d3af7cd39, "Image File Is Not The Right Size. "))
				if (jexc != 0) {
					return 0
				}
				jm_appendint_1__hI(l_stringBuffer, jgetf_MINIMAGEFILESIZE(l_fileData))
				if (jexc != 0) {
					return 0
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_b9fcbe5c0e7c, "< > "))
				if (jexc != 0) {
					return 0
				}
				jm_appendint_1__hI(l_stringBuffer, jgetf_MAXIMAGEFILESIZE(l_fileData))
				if (jexc != 0) {
					return 0
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_2cb5532ce722, "<br />"))
				if (jexc != 0) {
					return 0
				}
			}
		}
	}
	return 0
	return 0
}
func UpdateFileValidationView__m_getTransformInfoInterface_0(this int64) int64 {
	return InventoryItemView__m_getTransformInfoInterface_0(this)
	return 0
	return 0
}
var jls_7296143b73cc int64 = 0
var jls_0e725042f0b9 int64 = 0
var jls_7afbe06a82d5 int64 = 0
var jls_595001ed5a28 int64 = 0
var jls_baac577a97ac int64 = 0
var jls_e90de8618f5a int64 = 0
var jls_50d2fd0ad330 int64 = 0
var jls_96f2f12eb471 int64 = 0
var jls_6f5250c7b676 int64 = 0
var jls_536e5a433e1e int64 = 0
var jls_a8582e95de62 int64 = 0
var jls_7fc473b1d3ed int64 = 0
var jls_2cb5532ce722 int64 = 0
var jls_487d3af7cd39 int64 = 0
var jls_b9fcbe5c0e7c int64 = 0

