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
// jclass DownloadableInventoryItemView extends HttpStoreComponentView implements RequestMapInterface
// jfield DownloadableInventoryItemView logUtil basicItemData request id itemInterface downloadableItem requestHashMap
var DownloadableInventoryItemView__sinit int64 = 0
var DownloadableInventoryItemView__sv_TYPE_ID int64 = 0
func DownloadableInventoryItemView__sget_TYPE_ID() int64 {
	DownloadableInventoryItemView__clinit()
	return DownloadableInventoryItemView__sv_TYPE_ID
	return 0
}
func DownloadableInventoryItemView__sset_TYPE_ID(v int64) int64 {
	DownloadableInventoryItemView__clinit()
	DownloadableInventoryItemView__sv_TYPE_ID = v
	return v
	return 0
}
func DownloadableInventoryItemView__clinit() int64 {
	if (DownloadableInventoryItemView__sinit != 0) {
		return 0
	}
	DownloadableInventoryItemView__sinit = 1
	HttpStoreComponentView__clinit()
	DownloadableInventoryItemView__sv_TYPE_ID = 11
	return 0
	return 0
}
func DownloadableInventoryItemView__initFields(this int64) int64 {
	DownloadableInventoryItemView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	DownloadableInventoryItemView__uset_basicItemData(this, BasicItemData__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DownloadableInventoryItemView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	HttpStoreComponentView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	DownloadableInventoryItemView__initFields(this)
	DownloadableInventoryItemView__uset_request(this, jm_getRequest_0(jm_getPageContext_0(this)))
	if (jexc != 0) {
		return 0
	}
	jm_getFormData_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DownloadableInventoryItemView__new_1(p_transformInfoInterface int64) int64 {
	DownloadableInventoryItemView__clinit()
	var this int64 = jnew(jcid_DownloadableInventoryItemView, jsize_DownloadableInventoryItemView)
	_ = this
	DownloadableInventoryItemView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func DownloadableInventoryItemView__init_2(this int64, p_transformInfoInterface int64, p_empty int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	var l_empty int64 = p_empty
	_ = l_empty
	HttpStoreComponentView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	DownloadableInventoryItemView__initFields(this)
	DownloadableInventoryItemView__uset_request(this, jm_getRequest_0(jm_getPageContext_0(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DownloadableInventoryItemView__new_2(p_transformInfoInterface int64, p_empty int64) int64 {
	DownloadableInventoryItemView__clinit()
	var this int64 = jnew(jcid_DownloadableInventoryItemView, jsize_DownloadableInventoryItemView)
	_ = this
	DownloadableInventoryItemView__init_2(this, p_transformInfoInterface, p_empty)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func DownloadableInventoryItemView__m_getTypeId_0(this int64) int64 {
	return DownloadableInventoryItemView__sget_TYPE_ID()
	return 0
	return 0
}
func DownloadableInventoryItemView__m_getFormData_0(this int64) int64 {
	jm_setRequestHashMap_1__hU(this, jm_toHashMap_0(MultipartRequestParams__new_1(DownloadableInventoryItemView__uget_request(this))))
	if (jexc != 0) {
		return 0
	}
	DownloadableInventoryItemView__uset_id(this, jm_get_1__hS(jm_getRequestHashMap_0(this), jgetf_ID(DownloadableInventoryItemView__uget_basicItemData(this))))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DownloadableInventoryItemView__m_addDomNodeInterfaces_0(this int64) int64 {
	var l_vector int64 = BasicArrayListD__new_0()
	_ = l_vector
	if (jexc != 0) {
		return 0
	}
	if jt(jb((DownloadableInventoryItemView__uget_downloadableItem(this) != 0))) {
		jm_add_1__hO(l_vector, DownloadableItemView__new_1(DownloadableInventoryItemView__uget_downloadableItem(this)))
		if (jexc != 0) {
			return 0
		}
	}
	jm_addDomNodeInterface_1__hO(this, BasicItemView__new_2(DownloadableInventoryItemView__uget_itemInterface(this), l_vector))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DownloadableInventoryItemView__m_view_0(this int64) int64 {
	for {
		jm_addDomNodeInterfaces_0(this)
		if (jexc != 0) {
			break
		}
		return HttpStoreComponentView__m_view_0(this)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(DownloadableInventoryItemView__uget_logUtil(this), jgetf_EXCEPTION(DownloadableInventoryItemView__uget_commonStrings(this)), this, jr_literal(&jls_31561f353a43, "view()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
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
func DownloadableInventoryItemView__m_processFile_1__pO(this int64, p_fileItem int64) int64 {
	var l_fileItem int64 = p_fileItem
	_ = l_fileItem
	var l_fileName int64 = jm_getName_0(l_fileItem)
	_ = l_fileName
	if (jexc != 0) {
		return 0
	}
	var l_fullPath int64 = jm_getItemFilePath_0(this)
	_ = l_fullPath
	if (jexc != 0) {
		return 0
	}
	var l_itemResourceFile int64 = AbFile__s_createAbFile_1__hS(l_fullPath)
	_ = l_itemResourceFile
	if (jexc != 0) {
		return 0
	}
	jm_mkdir_0(l_itemResourceFile)
	if (jexc != 0) {
		return 0
	}
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_fullPath)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_fileName)
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(DownloadableInventoryItemView__uget_logUtil(this), jr_concat(jr_literal(&jls_967486213c15, "FileName: "), l_fileName), this, jr_literal(&jls_4c171f011f1c, "processFile()"))
	if (jexc != 0) {
		return 0
	}
	var l_file int64 = AbFile__s_createAbFile_1__hS(jm_toString_0(l_stringBuffer))
	_ = l_file
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(DownloadableInventoryItemView__uget_logUtil(this), jm_getPath_0(l_file), this, jr_literal(&jls_7e325f9ad413, "processFiles()"))
	if (jexc != 0) {
		return 0
	}
	jm_createNewFile_0(l_file)
	if (jexc != 0) {
		return 0
	}
	var l_byteArray int64 = jm_get_0(l_fileItem)
	_ = l_byteArray
	if (jexc != 0) {
		return 0
	}
	jm_write_2__hOO(FileUtil__s_getInstance_0(), ByteArrayInputStream__new_1(l_byteArray), l_file)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DownloadableInventoryItemView__m_unzip_1__pO(this int64, p_fileItem int64) int64 {
	var l_fileItem int64 = p_fileItem
	_ = l_fileItem
	var l_fileName int64 = jm_getName_0(l_fileItem)
	_ = l_fileName
	if (jexc != 0) {
		return 0
	}
	var l_fullPath int64 = jm_getItemFilePath_0(this)
	_ = l_fullPath
	if (jexc != 0) {
		return 0
	}
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_fullPath)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_fileName)
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(DownloadableInventoryItemView__uget_logUtil(this), jr_concat(jr_literal(&jls_967486213c15, "FileName: "), l_fileName), this, jr_literal(&jls_4c880f8b5a2a, "unzip()"))
	if (jexc != 0) {
		return 0
	}
	var l_file int64 = AbFile__s_createAbFile_1__hS(jm_toString_0(l_stringBuffer))
	_ = l_file
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(DownloadableInventoryItemView__uget_logUtil(this), jm_getPath_0(l_file), this, jr_literal(&jls_4c880f8b5a2a, "unzip()"))
	if (jexc != 0) {
		return 0
	}
	jm_unzip_3__hSOS(ZipFileUtil__s_getInstance_0(), l_fullPath, l_file, l_fileName)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DownloadableInventoryItemView__m_getItemFilePath_0(this int64) int64 {
	var l_storeFrontInterface int64 = StoreFrontFactory__s_getInstance_1__hS(jm_getStoreName_0(jm_getWeblisketSession_0(this)))
	_ = l_storeFrontInterface
	if (jexc != 0) {
		return 0
	}
	var l_filePathData int64 = FilePathData__s_getInstance_0()
	_ = l_filePathData
	if (jexc != 0) {
		return 0
	}
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, URLGLOBALS__s_getWebappPath_0())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_getCurrentHostNamePath_0(l_storeFrontInterface))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_getCategory_0(DownloadableInventoryItemView__uget_itemInterface(this)))
	if (jexc != 0) {
		return 0
	}
	jm_appendchar_1__hC(l_stringBuffer, jgetf_SEPARATORCHAR(l_filePathData))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_getId_0(DownloadableInventoryItemView__uget_itemInterface(this)))
	if (jexc != 0) {
		return 0
	}
	jm_appendchar_1__hC(l_stringBuffer, jgetf_SEPARATORCHAR(l_filePathData))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_getId_0(DownloadableInventoryItemView__uget_downloadableItem(this)))
	if (jexc != 0) {
		return 0
	}
	jm_appendchar_1__hC(l_stringBuffer, jgetf_SEPARATORCHAR(l_filePathData))
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
func DownloadableInventoryItemView__m_setRequestHashMap_1__pO(this int64, p_requestHashMap int64) int64 {
	var l_requestHashMap int64 = p_requestHashMap
	_ = l_requestHashMap
	DownloadableInventoryItemView__uset_requestHashMap(this, l_requestHashMap)
	return 0
	return 0
}
func DownloadableInventoryItemView__m_getRequestHashMap_0(this int64) int64 {
	return DownloadableInventoryItemView__uget_requestHashMap(this)
	return 0
	return 0
}
func DownloadableInventoryItemView__m_getDownloadableItem_0(this int64) int64 {
	return DownloadableInventoryItemView__uget_downloadableItem(this)
	return 0
	return 0
}
var jls_31561f353a43 int64 = 0
var jls_967486213c15 int64 = 0
var jls_4c171f011f1c int64 = 0
var jls_7e325f9ad413 int64 = 0
var jls_4c880f8b5a2a int64 = 0

