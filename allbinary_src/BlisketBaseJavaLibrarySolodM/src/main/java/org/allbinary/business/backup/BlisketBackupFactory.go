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
// jpackage org.allbinary.business.backup
// jclass BlisketBackupFactory extends Object
// jfield BlisketBackupFactory logUtil stringUtil commonStrings directory
var BlisketBackupFactory__sinit int64 = 0
var BlisketBackupFactory__sv_instance int64 = 0
func BlisketBackupFactory__sget_instance() int64 {
	BlisketBackupFactory__clinit()
	return BlisketBackupFactory__sv_instance
	return 0
}
func BlisketBackupFactory__sset_instance(v int64) int64 {
	BlisketBackupFactory__clinit()
	BlisketBackupFactory__sv_instance = v
	return v
	return 0
}
func BlisketBackupFactory__clinit() int64 {
	if (BlisketBackupFactory__sinit != 0) {
		return 0
	}
	BlisketBackupFactory__sinit = 1
	Object__clinit()
	BlisketBackupFactory__sv_instance = BlisketBackupFactory__new_0()
	return 0
	return 0
}
func BlisketBackupFactory__initFields(this int64) int64 {
	BlisketBackupFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	BlisketBackupFactory__uset_stringUtil(this, StringUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	BlisketBackupFactory__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	BlisketBackupFactory__uset_directory(this, Directory__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BlisketBackupFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return BlisketBackupFactory__initFields(this)
	return 0
}
func BlisketBackupFactory__new_0() int64 {
	BlisketBackupFactory__clinit()
	var this int64 = jnew(jcid_BlisketBackupFactory, jsize_BlisketBackupFactory)
	_ = this
	BlisketBackupFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BlisketBackupFactory__s_getInstance_0() int64 {
	BlisketBackupFactory__clinit()
	return BlisketBackupFactory__sget_instance()
	return 0
	return 0
}
func BlisketBackupFactory__m_getFileBasicArrayList_1__pS(this int64, p_pathString int64) int64 {
	var l_pathString int64 = p_pathString
	_ = l_pathString
	var l_path int64 = AbPath__new_2(l_pathString, jgetf_EMPTY_STRING(BlisketBackupFactory__uget_stringUtil(this)))
	_ = l_path
	if (jexc != 0) {
		return 0
	}
	var l_file int64 = AbFile__s_createAbFileFromAbPath_1__hO(l_path)
	_ = l_file
	if (jexc != 0) {
		return 0
	}
	return jm_search_2__hOZ(BlisketBackupFactory__uget_directory(this), l_file, 1)
	return 0
	return 0
}
func BlisketBackupFactory__m_backup_0(this int64) int64 {
	for {
		jm_putF_3__hSOS(BlisketBackupFactory__uget_logUtil(this), jgetf_START(BlisketBackupFactory__uget_commonStrings(this)), this, jr_literal(&jls_7e3f277eb64b, "backup()"))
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
		jm_append_1__hS(l_stringBuffer, jgetf_BACKUP_PATH(PATH_GLOBALS__s_getInstance_0()))
		if (jexc != 0) {
			break
		}
		var l_backupPath int64 = jm_toString_0(l_stringBuffer)
		_ = l_backupPath
		if (jexc != 0) {
			break
		}
		var l_path int64 = AbPath__new_2(l_backupPath, jgetf_EMPTY_STRING(BlisketBackupFactory__uget_stringUtil(this)))
		_ = l_path
		if (jexc != 0) {
			break
		}
		var l_fileBasicArrayList int64 = jm_getFileBasicArrayList_1__hS(this, l_backupPath)
		_ = l_fileBasicArrayList
		if (jexc != 0) {
			break
		}
		jm_backup_2__hOS(this, l_fileBasicArrayList, jr_concat(jm_toFileSystemString_0(l_path), jr_literal(&jls_feb3de71bede, "backup.zip")))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(BlisketBackupFactory__uget_logUtil(this), jgetf_EXCEPTION(BlisketBackupFactory__uget_commonStrings(this)), this, jr_literal(&jls_7e3f277eb64b, "backup()"), l_e)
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
func BlisketBackupFactory__m_backupViews_0(this int64) int64 {
	for {
		jm_putF_3__hSOS(BlisketBackupFactory__uget_logUtil(this), jgetf_START(BlisketBackupFactory__uget_commonStrings(this)), this, jr_literal(&jls_db37d7657c04, "backupViews()"))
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
		jm_append_1__hS(l_stringBuffer, jgetf_BACKUP_PATH(PATH_GLOBALS__s_getInstance_0()))
		if (jexc != 0) {
			break
		}
		var l_backupPath int64 = jm_toString_0(l_stringBuffer)
		_ = l_backupPath
		if (jexc != 0) {
			break
		}
		var l_path int64 = AbPath__new_2(l_backupPath, jgetf_EMPTY_STRING(BlisketBackupFactory__uget_stringUtil(this)))
		_ = l_path
		if (jexc != 0) {
			break
		}
		var l_fileBasicArrayList int64 = BasicArrayListD__new_0()
		_ = l_fileBasicArrayList
		if (jexc != 0) {
			break
		}
		var l_storeFrontsEntity int64 = jm_getStoreFrontsEntityInstance_0(StoreFrontsEntityFactory__s_getInstance_0())
		_ = l_storeFrontsEntity
		if (jexc != 0) {
			break
		}
		var l_storeFrontNamesBasicArrayList int64 = jm_getStoreFrontNames_0(l_storeFrontsEntity)
		_ = l_storeFrontNamesBasicArrayList
		if (jexc != 0) {
			break
		}
		var l_size int64 = jm_size_0(l_storeFrontNamesBasicArrayList)
		_ = l_size
		if (jexc != 0) {
			break
		}
		var l_nextStore int64 = 0
		_ = l_nextStore
		var l_viewsPath int64 = 0
		_ = l_viewsPath
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N75444 bool = true
			_ = jfirst_N75444
			for {
				if (!jfirst_N75444) {
					l_index = ji((l_index + 1))
				}
				jfirst_N75444 = false
				if (!jt(jb((l_index < l_size)))) {
					break
				}
				l_nextStore = jm_get_1__hI(l_storeFrontNamesBasicArrayList, l_index)
				if (jexc != 0) {
					break
				}
				jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, URLGLOBALS__s_getWebappPath_0())
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jgetf_VIEWS_PATH(PATH_GLOBALS__s_getInstance_0()))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, l_nextStore)
				if (jexc != 0) {
					break
				}
				l_viewsPath = jm_toString_0(l_stringBuffer)
				if (jexc != 0) {
					break
				}
				jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_4f1c9ee5f515, "Backup Store Views: "))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, l_nextStore)
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c88ac1a45adc, " from: "))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, l_viewsPath)
				if (jexc != 0) {
					break
				}
				PreLogUtil__s_put_3__hSOS(jm_toString_0(l_stringBuffer), this, jr_literal(&jls_db37d7657c04, "backupViews()"))
				if (jexc != 0) {
					break
				}
				jm_addAllList_1__hO(l_fileBasicArrayList, jm_getFileBasicArrayList_1__hS(this, l_viewsPath))
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			break
		}
		jm_backup_2__hOS(this, l_fileBasicArrayList, jr_concat(jm_toFileSystemString_0(l_path), jr_literal(&jls_61a573f787e1, "backupViews.zip")))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(BlisketBackupFactory__uget_logUtil(this), jgetf_EXCEPTION(BlisketBackupFactory__uget_commonStrings(this)), this, jr_literal(&jls_db37d7657c04, "backupViews()"), l_e)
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
func BlisketBackupFactory__m_backupResources_0(this int64) int64 {
	for {
		jm_putF_3__hSOS(BlisketBackupFactory__uget_logUtil(this), jgetf_START(BlisketBackupFactory__uget_commonStrings(this)), this, jr_literal(&jls_25fd171ab660, "backupResources()"))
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
		jm_append_1__hS(l_stringBuffer, jgetf_BACKUP_PATH(PATH_GLOBALS__s_getInstance_0()))
		if (jexc != 0) {
			break
		}
		var l_backupPath int64 = jm_toString_0(l_stringBuffer)
		_ = l_backupPath
		if (jexc != 0) {
			break
		}
		var l_path int64 = AbPath__new_2(l_backupPath, jgetf_EMPTY_STRING(BlisketBackupFactory__uget_stringUtil(this)))
		_ = l_path
		if (jexc != 0) {
			break
		}
		var l_fileBasicArrayList int64 = BasicArrayListD__new_0()
		_ = l_fileBasicArrayList
		if (jexc != 0) {
			break
		}
		var l_storeFrontsEntity int64 = jm_getStoreFrontsEntityInstance_0(StoreFrontsEntityFactory__s_getInstance_0())
		_ = l_storeFrontsEntity
		if (jexc != 0) {
			break
		}
		var l_storeFrontNamesBasicArrayList int64 = jm_getStoreFrontNames_0(l_storeFrontsEntity)
		_ = l_storeFrontNamesBasicArrayList
		if (jexc != 0) {
			break
		}
		var l_size int64 = jm_size_0(l_storeFrontNamesBasicArrayList)
		_ = l_size
		if (jexc != 0) {
			break
		}
		var l_nextStore int64 = 0
		_ = l_nextStore
		var l_storeFrontInterface int64 = 0
		_ = l_storeFrontInterface
		var l_resourcesPath int64 = 0
		_ = l_resourcesPath
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N76794 bool = true
			_ = jfirst_N76794
			for {
				if (!jfirst_N76794) {
					l_index = ji((l_index + 1))
				}
				jfirst_N76794 = false
				if (!jt(jb((l_index < l_size)))) {
					break
				}
				l_nextStore = jm_get_1__hI(l_storeFrontNamesBasicArrayList, l_index)
				if (jexc != 0) {
					break
				}
				l_storeFrontInterface = jm_getStoreFrontInterface_1__hS(l_storeFrontsEntity, l_nextStore)
				if (jexc != 0) {
					break
				}
				jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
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
				jm_append_1__hS(l_stringBuffer, jm_getCategoryPath_0(l_storeFrontInterface))
				if (jexc != 0) {
					break
				}
				l_resourcesPath = jm_toString_0(l_stringBuffer)
				if (jexc != 0) {
					break
				}
				jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_047a475d5001, "Backup Store Resrouces: "))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, l_nextStore)
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c88ac1a45adc, " from: "))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, l_resourcesPath)
				if (jexc != 0) {
					break
				}
				PreLogUtil__s_put_3__hSOS(jm_toString_0(l_stringBuffer), this, jr_literal(&jls_25fd171ab660, "backupResources()"))
				if (jexc != 0) {
					break
				}
				jm_addAllList_1__hO(l_fileBasicArrayList, jm_getFileBasicArrayList_1__hS(this, l_resourcesPath))
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			break
		}
		jm_backup_2__hOS(this, l_fileBasicArrayList, jr_concat(jm_toFileSystemString_0(l_path), jr_literal(&jls_ec83a9f3d1b6, "backupResources.zip")))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(BlisketBackupFactory__uget_logUtil(this), jgetf_EXCEPTION(BlisketBackupFactory__uget_commonStrings(this)), this, jr_literal(&jls_25fd171ab660, "backupResources()"), l_e)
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
func BlisketBackupFactory__m_backupJsps_0(this int64) int64 {
	for {
		jm_putF_3__hSOS(BlisketBackupFactory__uget_logUtil(this), jgetf_START(BlisketBackupFactory__uget_commonStrings(this)), this, jr_literal(&jls_cb7bfbc62d76, "backupJsps()"))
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
		jm_append_1__hS(l_stringBuffer, jgetf_BACKUP_PATH(PATH_GLOBALS__s_getInstance_0()))
		if (jexc != 0) {
			break
		}
		var l_backupPath int64 = jm_toString_0(l_stringBuffer)
		_ = l_backupPath
		if (jexc != 0) {
			break
		}
		var l_path int64 = AbPath__new_2(l_backupPath, jgetf_EMPTY_STRING(BlisketBackupFactory__uget_stringUtil(this)))
		_ = l_path
		if (jexc != 0) {
			break
		}
		var l_fileBasicArrayList int64 = BasicArrayListD__new_0()
		_ = l_fileBasicArrayList
		if (jexc != 0) {
			break
		}
		var l_storeFrontsEntity int64 = jm_getStoreFrontsEntityInstance_0(StoreFrontsEntityFactory__s_getInstance_0())
		_ = l_storeFrontsEntity
		if (jexc != 0) {
			break
		}
		var l_storeFrontNamesBasicArrayList int64 = jm_getStoreFrontNames_0(l_storeFrontsEntity)
		_ = l_storeFrontNamesBasicArrayList
		if (jexc != 0) {
			break
		}
		var l_size int64 = jm_size_0(l_storeFrontNamesBasicArrayList)
		_ = l_size
		if (jexc != 0) {
			break
		}
		var l_nextStore int64 = 0
		_ = l_nextStore
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N78134 bool = true
			_ = jfirst_N78134
			for {
				if (!jfirst_N78134) {
					l_index = ji((l_index + 1))
				}
				jfirst_N78134 = false
				if (!jt(jb((l_index < l_size)))) {
					break
				}
				l_nextStore = jm_get_1__hI(l_storeFrontNamesBasicArrayList, l_index)
				if (jexc != 0) {
					break
				}
				PreLogUtil__s_put_3__hSOS(jr_concat(jr_literal(&jls_b8bb9f246d77, "Backup Store Jsps: "), l_nextStore), this, jr_literal(&jls_cb7bfbc62d76, "backupJsps()"))
				if (jexc != 0) {
					break
				}
				jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, URLGLOBALS__s_getWebappPath_0())
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, l_nextStore)
				if (jexc != 0) {
					break
				}
				jm_addAllList_1__hO(l_fileBasicArrayList, jm_getFileBasicArrayList_1__hS(this, jm_toString_0(l_stringBuffer)))
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			break
		}
		jm_backup_2__hOS(this, l_fileBasicArrayList, jr_concat(jm_toFileSystemString_0(l_path), jr_literal(&jls_19b4ac35a8bb, "backupJsps.zip")))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(BlisketBackupFactory__uget_logUtil(this), jgetf_EXCEPTION(BlisketBackupFactory__uget_commonStrings(this)), this, jr_literal(&jls_cb7bfbc62d76, "backupJsps()"), l_e)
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
func BlisketBackupFactory__m_backup_2__pOS(this int64, p_fileBasicArrayList int64, p_zipFile int64) int64 {
	var l_fileBasicArrayList int64 = p_fileBasicArrayList
	_ = l_fileBasicArrayList
	var l_zipFile int64 = p_zipFile
	_ = l_zipFile
	for {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_1f9b61e07dfb, "ZipFile: "))
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, l_zipFile)
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_bbdd49793f37, " BasicArrayList: "))
		if (jexc != 0) {
			break
		}
		jm_appendint_1__hI(l_stringBuffer, jm_size_0(l_fileBasicArrayList))
		if (jexc != 0) {
			break
		}
		PreLogUtil__s_put_3__hSOS(jr_concat(jr_literal(&jls_253b5588d619, "Creating Backup Zip File: "), jm_toString_0(l_stringBuffer)), this, jr_literal(&jls_7e3f277eb64b, "backup()"))
		if (jexc != 0) {
			break
		}
		jm_create_2__hSO(ZipFileUtil__s_getInstance_0(), l_zipFile, l_fileBasicArrayList)
		if (jexc != 0) {
			break
		}
		jm_putF_3__hSOS(BlisketBackupFactory__uget_logUtil(this), jr_literal(&jls_528c186aba2d, "Created Backup Zip File"), this, jr_literal(&jls_7e3f277eb64b, "backup()"))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(BlisketBackupFactory__uget_logUtil(this), jgetf_EXCEPTION(BlisketBackupFactory__uget_commonStrings(this)), this, jr_literal(&jls_7e3f277eb64b, "backup()"), l_e)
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
var jls_7e3f277eb64b int64 = 0
var jls_feb3de71bede int64 = 0
var jls_db37d7657c04 int64 = 0
var jls_4f1c9ee5f515 int64 = 0
var jls_c88ac1a45adc int64 = 0
var jls_61a573f787e1 int64 = 0
var jls_25fd171ab660 int64 = 0
var jls_047a475d5001 int64 = 0
var jls_ec83a9f3d1b6 int64 = 0
var jls_cb7bfbc62d76 int64 = 0
var jls_b8bb9f246d77 int64 = 0
var jls_19b4ac35a8bb int64 = 0
var jls_1f9b61e07dfb int64 = 0
var jls_bbdd49793f37 int64 = 0
var jls_253b5588d619 int64 = 0
var jls_528c186aba2d int64 = 0

