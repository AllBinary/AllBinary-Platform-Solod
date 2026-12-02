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
// jpackage org.allbinary.logic.io.file.directory
// jclass Directory extends Object
var Directory__sinit int64 = 0
var Directory__sv_instance int64 = 0
func Directory__sget_instance() int64 {
	Directory__clinit()
	return Directory__sv_instance
	return 0
}
func Directory__sset_instance(v int64) int64 {
	Directory__clinit()
	Directory__sv_instance = v
	return v
	return 0
}
func Directory__clinit() int64 {
	if (Directory__sinit != 0) {
		return 0
	}
	Directory__sinit = 1
	Object__clinit()
	Directory__sv_instance = Directory__new_0()
	return 0
	return 0
}
func Directory__initFields(this int64) int64 {
	return 0
	return 0
}
func Directory__s_getInstance_0() int64 {
	Directory__clinit()
	return Directory__sget_instance()
	return 0
	return 0
}
func Directory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	Directory__initFields(this)
	return 0
	return 0
}
func Directory__new_0() int64 {
	Directory__clinit()
	var this int64 = jnew(jcid_Directory, jsize_Directory)
	_ = this
	Directory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func Directory__m_create_1__pO(this int64, p_directoryAbPath int64) int64 {
	var l_directoryAbPath int64 = p_directoryAbPath
	_ = l_directoryAbPath
	return jm_create_1__hS(this, jm_toFileSystemString_0(l_directoryAbPath))
	return 0
	return 0
}
func Directory__m_remove_1__pO(this int64, p_existingDirectoryAbPath int64) int64 {
	var l_existingDirectoryAbPath int64 = p_existingDirectoryAbPath
	_ = l_existingDirectoryAbPath
	jm_remove_1__hS(this, jm_toFileSystemString_0(l_existingDirectoryAbPath))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Directory__m_create_1__pS(this int64, p_directory int64) int64 {
	var l_directory int64 = p_directory
	_ = l_directory
	for {
		var l_directoryFile int64 = jm_getInstance_1__hS(FileFactory__s_getInstance_0(), l_directory)
		_ = l_directoryFile
		if (jexc != 0) {
			break
		}
		if jt(jnot(jm_isDirectory_0(l_directoryFile))) {
			PreLogUtil__s_put_3__hSOS(jr_concat(jr_literal(&jls_a56491d6f759, "Creating Directories: "), l_directory), this, jr_literal(&jls_8fc7d2a8450c, "create"))
			if (jexc != 0) {
				break
			}
			if jt(jnot(jm_mkdirs_0(l_directoryFile))) {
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
		PreLogUtil__s_putOE_4__hSOSU(jr_concat(jr_literal(&jls_da86d7d0be79, "Error Creating Directories: "), l_directory), this, jr_literal(&jls_8fc7d2a8450c, "create"), l_e)
		if (jexc != 0) {
			return 0
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Directory__m_remove_1__pS(this int64, p_existingDirectory int64) int64 {
	var l_existingDirectory int64 = p_existingDirectory
	_ = l_existingDirectory
	var l_existingDirectoryFile int64 = jm_getInstance_1__hS(FileFactory__s_getInstance_0(), l_existingDirectory)
	_ = l_existingDirectoryFile
	if (jexc != 0) {
		return 0
	}
	if jt(jm_isDirectory_0(l_existingDirectoryFile)) {
		if jt(jb((jr_alen(jm_list_0(l_existingDirectoryFile)) > 0))) {
			jthrow(Exception__new_1(jr_concat(jr_concat(jr_literal(&jls_77632233b18e, "Did not remove category: "), l_existingDirectory), jr_literal(&jls_7d4d97bc9c26, " because files exist"))))
			if (jexc != 0) {
				return 0
			}
		} else if jt(jm_delete_0(l_existingDirectoryFile)) {
			PreLogUtil__s_put_3__hSSS(jr_concat(jr_literal(&jls_85aca0ede052, "Successfully Removed: "), l_existingDirectory), jr_literal(&jls_6f01abe2cd3f, "Directory"), jr_literal(&jls_9a2dd32a509a, "remove"))
			if (jexc != 0) {
				return 0
			}
		}
	} else {
		jthrow(Exception__new_1(jr_concat(jr_literal(&jls_1d297679b623, "Category Directory Is Missing:"), l_existingDirectory)))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func Directory__m_search_2__pOO(this int64, p_fileFilter int64, p_file int64) int64 {
	var l_fileFilter int64 = p_fileFilter
	_ = l_fileFilter
	var l_file int64 = p_file
	_ = l_file
	return jm_search_3__hOOZ(this, l_fileFilter, l_file, 0)
	return 0
	return 0
}
func Directory__m_search_3__pOOZ(this int64, p_fileFilter int64, p_file int64, p_isRecursiveSearch int64) int64 {
	var l_fileFilter int64 = p_fileFilter
	_ = l_fileFilter
	var l_file int64 = p_file
	_ = l_file
	var l_isRecursiveSearch int64 = p_isRecursiveSearch
	_ = l_isRecursiveSearch
	var l_fileList int64 = BasicArrayListD__new_0()
	_ = l_fileList
	if (jexc != 0) {
		return 0
	}
	var l_recursiveFileList int64 = 0
	_ = l_recursiveFileList
	if jt(jm_isDirectory_0(l_file)) {
		var l_fileArray int64 = jm_listFilesFileFilter_1__hO(l_file, l_fileFilter)
		_ = l_fileArray
		if (jexc != 0) {
			return 0
		}
		if jt(jb((l_fileArray == 0))) {
			return l_fileList
		}
		var l_files int64 = FileWrapperUtil__s_wrapFiles_1__hA(l_fileArray)
		_ = l_files
		if (jexc != 0) {
			return 0
		}
		if jt(jb((l_files == 0))) {
			return l_fileList
		}
		var l_size int64 = jr_alen(l_files)
		_ = l_size
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N69872 bool = true
			_ = jfirst_N69872
			for {
				if (!jfirst_N69872) {
					l_index = ji((l_index + 1))
				}
				jfirst_N69872 = false
				if (!jt(jb((l_index < l_size)))) {
					break
				}
				jm_add_1__hO(l_fileList, jr_aget(l_files, l_index))
				if (jexc != 0) {
					break
				}
				if jt(l_isRecursiveSearch) {
					l_recursiveFileList = jm_search_3__hOOZ(this, l_fileFilter, jr_aget(l_files, l_index), l_isRecursiveSearch)
					if (jexc != 0) {
						break
					}
					jm_addAllList_1__hO(l_fileList, l_recursiveFileList)
					if (jexc != 0) {
						break
					}
				}
			}
		}
		if (jexc != 0) {
			return 0
		}
	}
	return l_fileList
	return 0
	return 0
}
func Directory__m_search_1__pO(this int64, p_file int64) int64 {
	var l_file int64 = p_file
	_ = l_file
	return jm_search_2__hOZ(this, l_file, 0)
	return 0
	return 0
}
func Directory__m_search_2__pOZ(this int64, p_file int64, p_isRecursiveSearch int64) int64 {
	var l_file int64 = p_file
	_ = l_file
	var l_isRecursiveSearch int64 = p_isRecursiveSearch
	_ = l_isRecursiveSearch
	var l_fileList int64 = BasicArrayListD__new_0()
	_ = l_fileList
	if (jexc != 0) {
		return 0
	}
	var l_recursiveFileList int64 = 0
	_ = l_recursiveFileList
	if jt(jm_isDirectory_0(l_file)) {
		var l_fileArray int64 = jm_listFiles_0(l_file)
		_ = l_fileArray
		if (jexc != 0) {
			return 0
		}
		if jt(jb((l_fileArray == 0))) {
			return l_fileList
		}
		var l_files int64 = FileWrapperUtil__s_wrapFiles_1__hA(l_fileArray)
		_ = l_files
		if (jexc != 0) {
			return 0
		}
		if jt(jb((l_files == 0))) {
			return l_fileList
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N70609 bool = true
			_ = jfirst_N70609
			for {
				if (!jfirst_N70609) {
					l_index = ji((l_index + 1))
				}
				jfirst_N70609 = false
				if (!jt(jb((l_index < jr_alen(l_files))))) {
					break
				}
				jm_add_1__hO(l_fileList, jr_aget(l_files, l_index))
				if (jexc != 0) {
					break
				}
				if jt(l_isRecursiveSearch) {
					l_recursiveFileList = jm_search_2__hOZ(this, jr_aget(l_files, l_index), l_isRecursiveSearch)
					if (jexc != 0) {
						break
					}
					jm_addAllList_1__hO(l_fileList, l_recursiveFileList)
					if (jexc != 0) {
						break
					}
				}
			}
		}
		if (jexc != 0) {
			return 0
		}
	}
	return l_fileList
	return 0
	return 0
}
func Directory__m_search_2__pSO(this int64, p_searchValue int64, p_file int64) int64 {
	var l_searchValue int64 = p_searchValue
	_ = l_searchValue
	var l_file int64 = p_file
	_ = l_file
	return jm_search_3__hSOZ(this, l_searchValue, l_file, 0)
	return 0
	return 0
}
func Directory__m_search_3__pSOZ(this int64, p_searchValue int64, p_file int64, p_isRecursiveSearch int64) int64 {
	var l_searchValue int64 = p_searchValue
	_ = l_searchValue
	var l_file int64 = p_file
	_ = l_file
	var l_isRecursiveSearch int64 = p_isRecursiveSearch
	_ = l_isRecursiveSearch
	var l_fileList int64 = BasicArrayListD__new_0()
	_ = l_fileList
	if (jexc != 0) {
		return 0
	}
	var l_recursiveFileList int64 = 0
	_ = l_recursiveFileList
	if jt(jm_isDirectory_0(l_file)) {
		var l_fileArray int64 = jm_listFiles_0(l_file)
		_ = l_fileArray
		if (jexc != 0) {
			return 0
		}
		if jt(jb((l_fileArray == 0))) {
			return l_fileList
		}
		var l_files int64 = FileWrapperUtil__s_wrapFiles_1__hA(l_fileArray)
		_ = l_files
		if (jexc != 0) {
			return 0
		}
		if jt(jb((l_files == 0))) {
			return l_fileList
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N71354 bool = true
			_ = jfirst_N71354
			for {
				if (!jfirst_N71354) {
					l_index = ji((l_index + 1))
				}
				jfirst_N71354 = false
				if (!jt(jb((l_index < jr_alen(l_files))))) {
					break
				}
				if jt(jb((jm_indexOf_1__hS(jm_getPath_0(jr_aget(l_files, l_index)), l_searchValue) >= 0))) {
					jm_add_1__hO(l_fileList, jr_aget(l_files, l_index))
					if (jexc != 0) {
						break
					}
				}
				if jt(l_isRecursiveSearch) {
					l_recursiveFileList = jm_search_3__hSOZ(this, l_searchValue, jr_aget(l_files, l_index), l_isRecursiveSearch)
					if (jexc != 0) {
						break
					}
					jm_addAllList_1__hO(l_fileList, l_recursiveFileList)
					if (jexc != 0) {
						break
					}
				}
			}
		}
		if (jexc != 0) {
			return 0
		}
	}
	return l_fileList
	return 0
	return 0
}
func Directory__m_search_2__pIO(this int64, p_level int64, p_file int64) int64 {
	var l_level int64 = p_level
	_ = l_level
	var l_file int64 = p_file
	_ = l_file
	return jm_search_3__hIOZ(this, l_level, l_file, 0)
	return 0
	return 0
}
func Directory__m_search_3__pIOZ(this int64, p_level int64, p_file int64, p_isRecursiveSearch int64) int64 {
	var l_level int64 = p_level
	_ = l_level
	var l_file int64 = p_file
	_ = l_file
	var l_isRecursiveSearch int64 = p_isRecursiveSearch
	_ = l_isRecursiveSearch
	var l_fileList int64 = BasicArrayListD__new_0()
	_ = l_fileList
	if (jexc != 0) {
		return 0
	}
	var l_recursiveFileList int64 = 0
	_ = l_recursiveFileList
	if jt(jm_isDirectory_0(l_file)) {
		var l_fileArray int64 = jm_listFiles_0(l_file)
		_ = l_fileArray
		if (jexc != 0) {
			return 0
		}
		if jt(jb((l_fileArray == 0))) {
			return l_fileList
		}
		var l_files int64 = FileWrapperUtil__s_wrapFiles_1__hA(l_fileArray)
		_ = l_files
		if (jexc != 0) {
			return 0
		}
		if jt(jb((l_files == 0))) {
			return l_fileList
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N72194 bool = true
			_ = jfirst_N72194
			for {
				if (!jfirst_N72194) {
					l_index = ji((l_index + 1))
				}
				jfirst_N72194 = false
				if (!jt(jb((l_index < jr_alen(l_files))))) {
					break
				}
				jm_add_1__hO(l_fileList, jr_aget(l_files, l_index))
				if (jexc != 0) {
					break
				}
				if jt(jb((l_level <= 0))) {
					return l_fileList
				}
				l_recursiveFileList = jm_search_3__hIOZ(this, ji((l_level - 1)), jr_aget(l_files, l_index), l_isRecursiveSearch)
				if (jexc != 0) {
					break
				}
				jm_addAllList_1__hO(l_fileList, l_recursiveFileList)
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			return 0
		}
	}
	return l_fileList
	return 0
	return 0
}
var jls_a56491d6f759 int64 = 0
var jls_8fc7d2a8450c int64 = 0
var jls_da86d7d0be79 int64 = 0
var jls_77632233b18e int64 = 0
var jls_7d4d97bc9c26 int64 = 0
var jls_85aca0ede052 int64 = 0
var jls_6f01abe2cd3f int64 = 0
var jls_9a2dd32a509a int64 = 0
var jls_1d297679b623 int64 = 0

