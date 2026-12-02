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
// jpackage org.allbinary.logic.io.file
// jclass FileListFetcher extends Object
// jfield FileListFetcher subDirectory
var FileListFetcher__sinit int64 = 0
var FileListFetcher__sv_instance int64 = 0
func FileListFetcher__sget_instance() int64 {
	FileListFetcher__clinit()
	return FileListFetcher__sv_instance
	return 0
}
func FileListFetcher__sset_instance(v int64) int64 {
	FileListFetcher__clinit()
	FileListFetcher__sv_instance = v
	return v
	return 0
}
func FileListFetcher__clinit() int64 {
	if (FileListFetcher__sinit != 0) {
		return 0
	}
	FileListFetcher__sinit = 1
	Object__clinit()
	FileListFetcher__sv_instance = FileListFetcher__new_0()
	return 0
	return 0
}
func FileListFetcher__initFields(this int64) int64 {
	FileListFetcher__uset_subDirectory(this, SubDirectory__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func FileListFetcher__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return FileListFetcher__initFields(this)
	return 0
}
func FileListFetcher__new_0() int64 {
	FileListFetcher__clinit()
	var this int64 = jnew(jcid_FileListFetcher, jsize_FileListFetcher)
	_ = this
	FileListFetcher__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func FileListFetcher__s_getInstance_0() int64 {
	FileListFetcher__clinit()
	return FileListFetcher__sget_instance()
	return 0
	return 0
}
func FileListFetcher__m_getFiles_1__pS(this int64, p_path int64) int64 {
	var l_path int64 = p_path
	_ = l_path
	for {
		var l_files int64 = jm_search_1__hU(FileListFetcher__uget_subDirectory(this), AbFile__s_createAbFile_1__hS(l_path))
		_ = l_files
		if (jexc != 0) {
			break
		}
		return l_files
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_printStackTrace_0(l_e)
		if (jexc != 0) {
			return 0
		}
		jr_println(jr_concat(jr_concat(jr_concat(jr_literal(&jls_b1867a11ff92, "Error: "), jr_strOf(l_e)), jr_literal(&jls_e7e1c51cb748, "\x0aMsg: ")), jm_getMessage_0(l_e)))
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
	return 0
}
func FileListFetcher__m_getFiles_2__pSA(this int64, p_path int64, p_includeExtensions int64) int64 {
	var l_path int64 = p_path
	_ = l_path
	var l_includeExtensions int64 = p_includeExtensions
	_ = l_includeExtensions
	for {
		var l_includeExtensionBasicArrayList int64 = BasicArrayListD__new_0()
		_ = l_includeExtensionBasicArrayList
		if (jexc != 0) {
			break
		}
		var l_size int64 = jr_alen(l_includeExtensions)
		_ = l_size
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N69323 bool = true
			_ = jfirst_N69323
			for {
				if (!jfirst_N69323) {
					l_index = ji((l_index + 1))
				}
				jfirst_N69323 = false
				if (!jt(jb((l_index < l_size)))) {
					break
				}
				jm_add_1__hS(l_includeExtensionBasicArrayList, jr_aget(l_includeExtensions, l_index))
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			break
		}
		var l_visitorFileFilter int64 = VisitorFileFilter__new_1(DirectoryOrIncludeFileExtensionBooleanFileVisitor__new_1(l_includeExtensionBasicArrayList))
		_ = l_visitorFileFilter
		if (jexc != 0) {
			break
		}
		var l_files int64 = jm_search_2__hOU(FileListFetcher__uget_subDirectory(this), l_visitorFileFilter, AbFile__s_createAbFile_1__hS(l_path))
		_ = l_files
		if (jexc != 0) {
			break
		}
		return l_files
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_printStackTrace_0(l_e)
		if (jexc != 0) {
			return 0
		}
		jr_println(jr_concat(jr_concat(jr_concat(jr_literal(&jls_b1867a11ff92, "Error: "), jr_strOf(l_e)), jr_literal(&jls_e7e1c51cb748, "\x0aMsg: ")), jm_getMessage_0(l_e)))
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
	return 0
}
func FileListFetcher__m_getFiles_2__pSS(this int64, p_path int64, p_includeExtension int64) int64 {
	var l_path int64 = p_path
	_ = l_path
	var l_includeExtension int64 = p_includeExtension
	_ = l_includeExtension
	for {
		var l_includeExtensionBasicArrayList int64 = BasicArrayListD__new_0()
		_ = l_includeExtensionBasicArrayList
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_includeExtensionBasicArrayList, l_includeExtension)
		if (jexc != 0) {
			break
		}
		var l_visitorFileFilter int64 = VisitorFileFilter__new_1(DirectoryOrIncludeFileExtensionBooleanFileVisitor__new_1(l_includeExtensionBasicArrayList))
		_ = l_visitorFileFilter
		if (jexc != 0) {
			break
		}
		var l_files int64 = jm_search_2__hOU(FileListFetcher__uget_subDirectory(this), l_visitorFileFilter, AbFile__s_createAbFile_1__hS(l_path))
		_ = l_files
		if (jexc != 0) {
			break
		}
		return l_files
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_printStackTrace_0(l_e)
		if (jexc != 0) {
			return 0
		}
		jr_println(jr_concat(jr_concat(jr_concat(jr_literal(&jls_b1867a11ff92, "Error: "), jr_strOf(l_e)), jr_literal(&jls_e7e1c51cb748, "\x0aMsg: ")), jm_getMessage_0(l_e)))
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
	return 0
}
func FileListFetcher__m_getFiles_3__pSSS(this int64, p_path int64, p_pathIncludes int64, p_includeExtension int64) int64 {
	var l_path int64 = p_path
	_ = l_path
	var l_pathIncludes int64 = p_pathIncludes
	_ = l_pathIncludes
	var l_includeExtension int64 = p_includeExtension
	_ = l_includeExtension
	for {
		var l_includeExtensionBasicArrayList int64 = BasicArrayListD__new_0()
		_ = l_includeExtensionBasicArrayList
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_includeExtensionBasicArrayList, l_includeExtension)
		if (jexc != 0) {
			break
		}
		var l_visitorFileFilter int64 = VisitorFileFilter__new_1(DirectoryOrIncludeFileExtensionBooleanFileVisitor__new_2(l_includeExtensionBasicArrayList, l_pathIncludes))
		_ = l_visitorFileFilter
		if (jexc != 0) {
			break
		}
		var l_files int64 = jm_search_2__hOU(FileListFetcher__uget_subDirectory(this), l_visitorFileFilter, AbFile__s_createAbFile_1__hS(l_path))
		_ = l_files
		if (jexc != 0) {
			break
		}
		return l_files
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_printStackTrace_0(l_e)
		if (jexc != 0) {
			return 0
		}
		jr_println(jr_concat(jr_concat(jr_concat(jr_literal(&jls_b1867a11ff92, "Error: "), jr_strOf(l_e)), jr_literal(&jls_e7e1c51cb748, "\x0aMsg: ")), jm_getMessage_0(l_e)))
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
	return 0
}
func FileListFetcher__m_getTrackedFiles_2__pSA(this int64, p_path int64, p_includeExtensions int64) int64 {
	var l_path int64 = p_path
	_ = l_path
	var l_includeExtensions int64 = p_includeExtensions
	_ = l_includeExtensions
	for {
		var l_includeExtensionBasicArrayList int64 = BasicArrayListD__new_0()
		_ = l_includeExtensionBasicArrayList
		if (jexc != 0) {
			break
		}
		var l_size int64 = jr_alen(l_includeExtensions)
		_ = l_size
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N70932 bool = true
			_ = jfirst_N70932
			for {
				if (!jfirst_N70932) {
					l_index = ji((l_index + 1))
				}
				jfirst_N70932 = false
				if (!jt(jb((l_index < l_size)))) {
					break
				}
				jm_add_1__hS(l_includeExtensionBasicArrayList, jr_aget(l_includeExtensions, l_index))
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			break
		}
		var l_visitorFileFilter int64 = VisitorFileFilter__new_1(DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor__new_1(l_includeExtensionBasicArrayList))
		_ = l_visitorFileFilter
		if (jexc != 0) {
			break
		}
		var l_files int64 = jm_search_2__hOU(FileListFetcher__uget_subDirectory(this), l_visitorFileFilter, AbFile__s_createAbFile_1__hS(l_path))
		_ = l_files
		if (jexc != 0) {
			break
		}
		return l_files
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_printStackTrace_0(l_e)
		if (jexc != 0) {
			return 0
		}
		jr_println(jr_concat(jr_concat(jr_concat(jr_literal(&jls_b1867a11ff92, "Error: "), jr_strOf(l_e)), jr_literal(&jls_e7e1c51cb748, "\x0aMsg: ")), jm_getMessage_0(l_e)))
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
	return 0
}
func FileListFetcher__m_getTrackedFiles_2__pSS(this int64, p_path int64, p_includeExtension int64) int64 {
	var l_path int64 = p_path
	_ = l_path
	var l_includeExtension int64 = p_includeExtension
	_ = l_includeExtension
	for {
		var l_includeExtensionBasicArrayList int64 = BasicArrayListD__new_0()
		_ = l_includeExtensionBasicArrayList
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_includeExtensionBasicArrayList, l_includeExtension)
		if (jexc != 0) {
			break
		}
		var l_visitorFileFilter int64 = VisitorFileFilter__new_1(DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor__new_1(l_includeExtensionBasicArrayList))
		_ = l_visitorFileFilter
		if (jexc != 0) {
			break
		}
		var l_files int64 = jm_search_2__hOU(FileListFetcher__uget_subDirectory(this), l_visitorFileFilter, AbFile__s_createAbFile_1__hS(l_path))
		_ = l_files
		if (jexc != 0) {
			break
		}
		return l_files
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_printStackTrace_0(l_e)
		if (jexc != 0) {
			return 0
		}
		jr_println(jr_concat(jr_concat(jr_concat(jr_literal(&jls_b1867a11ff92, "Error: "), jr_strOf(l_e)), jr_literal(&jls_e7e1c51cb748, "\x0aMsg: ")), jm_getMessage_0(l_e)))
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
	return 0
}
func FileListFetcher__m_getDirectories_1__pS(this int64, p_path int64) int64 {
	var l_path int64 = p_path
	_ = l_path
	for {
		var l_visitorFileFilter int64 = VisitorFileFilter__new_1(DirectoryBooleanFileVisitor__new_0())
		_ = l_visitorFileFilter
		if (jexc != 0) {
			break
		}
		var l_files int64 = jm_search_2__hOU(FileListFetcher__uget_subDirectory(this), l_visitorFileFilter, AbFile__s_createAbFile_1__hS(l_path))
		_ = l_files
		if (jexc != 0) {
			break
		}
		return l_files
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_printStackTrace_0(l_e)
		if (jexc != 0) {
			return 0
		}
		jr_println(jr_concat(jr_concat(jr_concat(jr_literal(&jls_b1867a11ff92, "Error: "), jr_strOf(l_e)), jr_literal(&jls_e7e1c51cb748, "\x0aMsg: ")), jm_getMessage_0(l_e)))
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
	return 0
}
var jls_b1867a11ff92 int64 = 0
var jls_e7e1c51cb748 int64 = 0

