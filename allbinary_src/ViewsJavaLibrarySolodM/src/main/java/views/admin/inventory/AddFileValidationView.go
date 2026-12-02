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
// jclass AddFileValidationView extends InventoryItemView implements ValidationComponentInterface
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
var AddFileValidationView__sv_NEXTSTEP int64 = 0
func AddFileValidationView__sget_NEXTSTEP() int64 {
	AddFileValidationView__clinit()
	return AddFileValidationView__sv_NEXTSTEP
	return 0
}
func AddFileValidationView__sset_NEXTSTEP(v int64) int64 {
	AddFileValidationView__clinit()
	AddFileValidationView__sv_NEXTSTEP = v
	return v
	return 0
}
func AddFileValidationView__clinit() int64 {
	if (AddFileValidationView__sinit != 0) {
		return 0
	}
	AddFileValidationView__sinit = 1
	InventoryItemView__clinit()
	AddFileValidationView__sv_ADDPRODUCT = jr_literal(&jls_b8ca5b867258, "Add Product")
	AddFileValidationView__sv_NEXTSTEP = jr_concat(jgetf_NEXT(CommonLabels__s_getInstance_0()), jr_literal(&jls_4b28c4c12def, " Step"))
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
	InventoryItemView__init_1(this, l_transformInfoInterface)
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
		if jt(jb((jt(jm_isEmpty_1__hS(StringValidationUtil__s_getInstance_0(), l_command)) || jt((jb((jt(jb((jm_compareTo_1__hS(l_command, AddFileValidationView__sget_ADDPRODUCT()) != 0))) && jt(jb((jm_compareTo_1__hS(l_command, AddFileValidationView__uget_NEXTSTEP(this)) != 0)))))))))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				var l_stringBuffer int64 = StringMaker__new_0()
				_ = l_stringBuffer
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_09a60bc6552c, "Invalid AdminCommand: "))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, l_command)
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_36b5fc9e3ef1, " must be: "))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, AddFileValidationView__sget_ADDPRODUCT())
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_ad81eb9ee6bc, " or "))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, AddFileValidationView__sget_NEXTSTEP())
				if (jexc != 0) {
					break
				}
				jm_putF_3__hSOS(AddFileValidationView__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_IS_VALID(AddFileValidationView__uget_commonStrings(this)))
				if (jexc != 0) {
					break
				}
			}
			return 0
		}
		var l_basicItemValidation int64 = BasicItemValidation__new_1(AddFileValidationView__uget_itemInterface(this))
		_ = l_basicItemValidation
		if (jexc != 0) {
			break
		}
		if jt(jb((jm_isValid_0(l_basicItemValidation) == 0))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hUOS(AddFileValidationView__uget_logUtil(this), jm_validationInfo_0(l_basicItemValidation), this, jgetf_IS_VALID(AddFileValidationView__uget_commonStrings(this)))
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
		jm_setCategory_1__hS(AddFileValidationView__uget_itemInterface(this), jr_concat(jm_getCategoryPath_0(l_storeFrontInterface), jm_getCategory_0(AddFileValidationView__uget_itemInterface(this))))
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
		if jt(jb((jm_getItem_1__hS(jm_getInventoryEntityInstance_0(InventoryEntityFactory__s_getInstance_0()), jm_getId_0(AddFileValidationView__uget_itemInterface(this))) != 0))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(AddFileValidationView__uget_logUtil(this), jr_literal(&jls_3e1f2f61b61e, "Item Already Exists"), this, jgetf_IS_VALID(AddFileValidationView__uget_commonStrings(this)))
				if (jexc != 0) {
					break
				}
			}
			return 0
		}
		var l_imageFileItemObject int64 = jm_get_1__hS(jm_getRequestHashMap_0(this), jgetf_IMAGE(AddFileValidationView__uget_basicItemData(this)))
		_ = l_imageFileItemObject
		if (jexc != 0) {
			break
		}
		if jt(jm_isValid_1__hO(HttpFileUploadUtil__s_getInstance_0(), l_imageFileItemObject)) {
			var l_fileItem int64 = l_imageFileItemObject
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
			}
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
		if jt(jb((jt(jm_isEmpty_1__hS(StringValidationUtil__s_getInstance_0(), l_command)) || jt((jb((jt(jb((jm_compareTo_1__hS(l_command, AddFileValidationView__sget_ADDPRODUCT()) != 0))) && jt(jb((jm_compareTo_1__hS(l_command, AddFileValidationView__uget_NEXTSTEP(this)) != 0)))))))))) {
			return jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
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
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_4772bd509acb, " does not exist.<br />"))
			if (jexc != 0) {
				break
			}
		}
		for {
			if jt(jb((jm_getItem_1__hS(jm_getInventoryEntityInstance_0(InventoryEntityFactory__s_getInstance_0()), jm_getId_0(AddFileValidationView__uget_itemInterface(this))) != 0))) {
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_46e9a80207c4, "Id is already in use. Refresh the page for a valid id.<br/>"))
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
				jm_putF_3__hSOS(AddFileValidationView__uget_logUtil(this), jr_literal(&jls_96f2f12eb471, "Existing Item With MoneyException"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"))
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			break
		}
		var l_anyType int64 = jm_get_1__hS(jm_getRequestHashMap_0(this), jgetf_IMAGE(AddFileValidationView__uget_basicItemData(this)))
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		if jt(jm_isValid_1__hO(HttpFileUploadUtil__s_getInstance_0(), l_anyType)) {
			var l_fileItem int64 = l_anyType
			_ = l_fileItem
			var l_fileName int64 = jm_getName_0(l_fileItem)
			_ = l_fileName
			if (jexc != 0) {
				break
			}
			var l_fileItemFieldName int64 = jm_getFieldName_0(l_fileItem)
			_ = l_fileItemFieldName
			if (jexc != 0) {
				break
			}
			var l_size int64 = jm_getSize_0(l_fileItem)
			_ = l_size
			if (jexc != 0) {
				break
			}
			jm_validationInfo_4__hOSSL(this, l_stringBuffer, l_fileName, l_fileItemFieldName, l_size)
			if (jexc != 0) {
				break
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
	if jt(jb((l_size > jgetf_MINIMAGEFILESIZE(l_fileData)))) {
		if jt(jb((l_size < jgetf_MAXIMAGEFILESIZE(l_fileData)))) {
			if jt(jnot(jm_isValidRequired_3__hSII(StringValidationUtil__s_getInstance_0(), l_fileName, jgetf_MINLEN(l_fileData), jgetf_MAXLEN(l_fileData)))) {
				return 0
			} else {
				var l_pathData int64 = AbPathData__s_getInstance_0()
				_ = l_pathData
				if (jexc != 0) {
					return 0
				}
				var l_extension int64 = jm_getExtension_1__hS(l_pathData, l_fileName)
				_ = l_extension
				if (jexc != 0) {
					return 0
				}
				var l_uploadMedia int64 = UploadMediaSingleton__s_getInstance_0()
				_ = l_uploadMedia
				if (jexc != 0) {
					return 0
				}
				if jt(jb((jt(jnot(jm_isWriterSupported_1__hS(l_uploadMedia, l_extension))) && jt(jnot(jm_isReaderSupported_1__hS(l_uploadMedia, l_extension)))))) {
					return 0
				}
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
				jm_putF_3__hSOS(AddFileValidationView__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_IS_VALID(AddFileValidationView__uget_commonStrings(this)))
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
			jm_appendint_1__hI(l_stringBuffer, jgetf_MINIMAGEFILESIZE(l_fileData))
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
func AddFileValidationView__m_validationInfo_4__pOSSL(this int64, p_stringBuffer int64, p_fileName int64, p_fileItemFieldName int64, p_size int64) int64 {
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
		if jt(jb((jm_compareTo_1__hS(l_fileItemFieldName, jgetf_IMAGE(AddFileValidationView__uget_basicItemData(this))) == 0))) {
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
					jm_append_1__hS(l_stringBuffer, jr_literal(&jls_aac111bfef80, " and <"))
					if (jexc != 0) {
						return 0
					}
					jm_appendint_1__hI(l_stringBuffer, jgetf_MAXLEN(l_fileData))
					if (jexc != 0) {
						return 0
					}
					jm_append_1__hS(l_stringBuffer, jr_literal(&jls_679476d5723c, "<br/>"))
					if (jexc != 0) {
						return 0
					}
				} else {
					var l_pathData int64 = AbPathData__s_getInstance_0()
					_ = l_pathData
					if (jexc != 0) {
						return 0
					}
					var l_extension int64 = jm_getExtension_1__hS(l_pathData, l_fileName)
					_ = l_extension
					if (jexc != 0) {
						return 0
					}
					var l_uploadMedia int64 = UploadMediaSingleton__s_getInstance_0()
					_ = l_uploadMedia
					if (jexc != 0) {
						return 0
					}
					if jt(jb((jt(jnot(jm_isWriterSupported_1__hS(l_uploadMedia, l_extension))) && jt(jnot(jm_isReaderSupported_1__hS(l_uploadMedia, l_extension)))))) {
						jm_append_1__hS(l_stringBuffer, jr_literal(&jls_f3a28dbd46cf, "Image type: "))
						if (jexc != 0) {
							return 0
						}
						jm_append_1__hS(l_stringBuffer, l_extension)
						if (jexc != 0) {
							return 0
						}
						jm_append_1__hS(l_stringBuffer, jr_literal(&jls_01b0b5b939d1, " not supported.<br />"))
						if (jexc != 0) {
							return 0
						}
					}
				}
			} else {
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_fa97df844ea1, "Image File Is To Large. "))
				if (jexc != 0) {
					return 0
				}
				jm_appendint_1__hI(l_stringBuffer, jgetf_MINIMAGEFILESIZE(l_fileData))
				if (jexc != 0) {
					return 0
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_d096c9f35c60, " < > "))
				if (jexc != 0) {
					return 0
				}
				jm_appendint_1__hI(l_stringBuffer, jgetf_MAXIMAGEFILESIZE(l_fileData))
				if (jexc != 0) {
					return 0
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_679476d5723c, "<br/>"))
				if (jexc != 0) {
					return 0
				}
			}
		}
	} else {
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c8d6a16028ba, "Image File Is To Small. "))
		if (jexc != 0) {
			return 0
		}
		jm_appendint_1__hI(l_stringBuffer, jgetf_MINIMAGEFILESIZE(l_fileData))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_d096c9f35c60, " < > "))
		if (jexc != 0) {
			return 0
		}
		jm_appendint_1__hI(l_stringBuffer, jgetf_MAXIMAGEFILESIZE(l_fileData))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_679476d5723c, "<br/>"))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func AddFileValidationView__m_getTransformInfoInterface_0(this int64) int64 {
	return InventoryItemView__m_getTransformInfoInterface_0(this)
	return 0
	return 0
}
var jls_b8ca5b867258 int64 = 0
var jls_4b28c4c12def int64 = 0
var jls_09a60bc6552c int64 = 0
var jls_36b5fc9e3ef1 int64 = 0
var jls_ad81eb9ee6bc int64 = 0
var jls_7afbe06a82d5 int64 = 0
var jls_3e1f2f61b61e int64 = 0
var jls_595001ed5a28 int64 = 0
var jls_679476d5723c int64 = 0
var jls_baac577a97ac int64 = 0
var jls_e90de8618f5a int64 = 0
var jls_faa498d20cf6 int64 = 0
var jls_4772bd509acb int64 = 0
var jls_46e9a80207c4 int64 = 0
var jls_96f2f12eb471 int64 = 0
var jls_326bcf2ce63a int64 = 0
var jls_cdc5e5a235ba int64 = 0
var jls_6f5250c7b676 int64 = 0
var jls_536e5a433e1e int64 = 0
var jls_0849bffd98c3 int64 = 0
var jls_a8582e95de62 int64 = 0
var jls_aac111bfef80 int64 = 0
var jls_f3a28dbd46cf int64 = 0
var jls_01b0b5b939d1 int64 = 0
var jls_fa97df844ea1 int64 = 0
var jls_d096c9f35c60 int64 = 0
var jls_c8d6a16028ba int64 = 0

