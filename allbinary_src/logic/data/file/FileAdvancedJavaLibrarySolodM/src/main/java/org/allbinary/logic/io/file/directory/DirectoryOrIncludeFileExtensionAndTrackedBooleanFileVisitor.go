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
// jclass DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor extends IncludeFileExtensionsBooleanFileVisitor
// jfield DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor trackedStrings gitProcessHelper includesString
var DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor__sinit int64 = 0
func DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor__clinit() int64 {
	if (DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor__sinit != 0) {
		return 0
	}
	DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor__sinit = 1
	IncludeFileExtensionsBooleanFileVisitor__clinit()
	return 0
	return 0
}
func DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor__initFields(this int64) int64 {
	DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor__uset_trackedStrings(this, TrackedStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor__uset_gitProcessHelper(this, GitProcessHelper__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor__init_1(this int64, p_filterStringBasicArrayList int64) int64 {
	var l_filterStringBasicArrayList int64 = p_filterStringBasicArrayList
	_ = l_filterStringBasicArrayList
	IncludeFileExtensionsBooleanFileVisitor__init_1(this, l_filterStringBasicArrayList)
	if (jexc != 0) {
		return 0
	}
	DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor__initFields(this)
	DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor__uset_includesString(this, 0)
	return 0
	return 0
}
func DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor__new_1(p_filterStringBasicArrayList int64) int64 {
	DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor__clinit()
	var this int64 = jnew(jcid_DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor, jsize_DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor)
	_ = this
	DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor__init_1(this, p_filterStringBasicArrayList)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor__init_2(this int64, p_filterStringBasicArrayList int64, p_includesString int64) int64 {
	var l_filterStringBasicArrayList int64 = p_filterStringBasicArrayList
	_ = l_filterStringBasicArrayList
	var l_includesString int64 = p_includesString
	_ = l_includesString
	IncludeFileExtensionsBooleanFileVisitor__init_1(this, l_filterStringBasicArrayList)
	if (jexc != 0) {
		return 0
	}
	DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor__initFields(this)
	DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor__uset_includesString(this, l_includesString)
	return 0
	return 0
}
func DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor__new_2(p_filterStringBasicArrayList int64, p_includesString int64) int64 {
	DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor__clinit()
	var this int64 = jnew(jcid_DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor, jsize_DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor)
	_ = this
	DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor__init_2(this, p_filterStringBasicArrayList, p_includesString)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor__m_visit_1__pO(this int64, p_file int64) int64 {
	var l_file int64 = p_file
	_ = l_file
	if jt(jm_isDirectory_0(l_file)) {
		return 1
	}
	if jt(jb((jt(jb((DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor__uget_includesString(this) == 0))) || jt(jb((jm_indexOf_1__hS(jm_getAbsolutePath_0(l_file), DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor__uget_includesString(this)) >= 0)))))) {
		return IncludeFileExtensionsBooleanFileVisitor__m_visit_1__hO(this, l_file)
	} else {
		return 0
	}
	return 0
	return 0
}
func DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor__m_visit_2__pOS(this int64, p_file int64, p_fileNameString int64) int64 {
	var l_file int64 = p_file
	_ = l_file
	var l_fileNameString int64 = p_fileNameString
	_ = l_fileNameString
	var l_filePath int64 = jm_getPath_0(l_file)
	_ = l_filePath
	if (jexc != 0) {
		return 0
	}
	if jt(IncludeFileExtensionsBooleanFileVisitor__m_visit_2__hOS(this, l_file, l_fileNameString)) {
		if jt(jnot((jb((jt(jb((jt(jm_contains_1__hS(l_filePath, jgetf_APPLICATION(DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor__uget_trackedStrings(this)))) || jt(jm_contains_1__hS(l_filePath, jgetf_APP(DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor__uget_trackedStrings(this))))))) || jt(jm_contains_1__hS(l_filePath, jgetf_HTML_TEMP(DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor__uget_trackedStrings(this))))))))) {
			if jt(jnot((jb((jt(jm_contains_1__hS(l_filePath, jgetf_TARGET_PATH_WINDOWS(DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor__uget_trackedStrings(this)))) || jt(jm_contains_1__hS(l_filePath, jgetf_TARGET_PATH_UNIX(DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor__uget_trackedStrings(this))))))))) {
				if jt(jm_isTracked_1__hO(DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor__uget_gitProcessHelper(this), l_file)) {
					return 1
				} else {
				}
			} else {
			}
		} else {
		}
	}
	return 0
	return 0
	return 0
}
func DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor__s_main_1__pA(p_args int64) int64 {
	DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor__clinit()
	var l_args int64 = p_args
	_ = l_args
	var l_commonFileStrings int64 = CommonDataFileStrings__s_getInstance_0()
	_ = l_commonFileStrings
	if (jexc != 0) {
		return 0
	}
	var l_list int64 = BasicArrayListD__new_0()
	_ = l_list
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_list, jgetf_JAVA(l_commonFileStrings))
	if (jexc != 0) {
		return 0
	}
	var l_filePath int64 = jr_literal(&jls_389760efa1c4, "G:\\mnt\\bc\\mydev\\games\\ZeptoRacer\\platform\\j2se\\ZeptoRacerStaticPathsJ2SEM\\target\\dependency\\org\\allbinary\\logic\\system\\security\\licensing\\ZeptoRacerPCClientInformation.java")
	_ = l_filePath
	var l_result int64 = jm_visit_1__hU(DirectoryOrIncludeFileExtensionAndTrackedBooleanFileVisitor__new_1(l_list), AbFile__s_createAbFileFromRawPath_1__hS(l_filePath))
	_ = l_result
	if (jexc != 0) {
		return 0
	}
	jr_println(jr_concat(jr_concat(l_filePath, jr_literal(&jls_241d8d250c17, " is Tracked: ")), jr_strOfBool(l_result)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_389760efa1c4 int64 = 0
var jls_241d8d250c17 int64 = 0

