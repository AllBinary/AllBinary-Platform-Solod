//
// * 
// * AllBinary Open License Version 1 
// * Copyright (c) 2026 AllBinary 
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
// jpackage org.allbinary.java.runtime.process.git
// jclass GitProcessHelper extends Object
// jfield GitProcessHelper trackedStrings
var GitProcessHelper__sinit int64 = 0
var GitProcessHelper__sv_instance int64 = 0
func GitProcessHelper__sget_instance() int64 {
	GitProcessHelper__clinit()
	return GitProcessHelper__sv_instance
	return 0
}
func GitProcessHelper__sset_instance(v int64) int64 {
	GitProcessHelper__clinit()
	GitProcessHelper__sv_instance = v
	return v
	return 0
}
func GitProcessHelper__clinit() int64 {
	if (GitProcessHelper__sinit != 0) {
		return 0
	}
	GitProcessHelper__sinit = 1
	Object__clinit()
	GitProcessHelper__sv_instance = GitProcessHelper__new_0()
	return 0
	return 0
}
func GitProcessHelper__initFields(this int64) int64 {
	GitProcessHelper__uset_trackedStrings(this, TrackedStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GitProcessHelper__s_getInstance_0() int64 {
	GitProcessHelper__clinit()
	return GitProcessHelper__sget_instance()
	return 0
	return 0
}
func GitProcessHelper__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GitProcessHelper__initFields(this)
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	var l_commonStrings int64 = CommonStrings__s_getInstance_0()
	_ = l_commonStrings
	if (jexc != 0) {
		return 0
	}
	var l_THIS_IS_SLOW int64 = jr_literal(&jls_f913935c046b, "This is slow consider path exclusion instead")
	_ = l_THIS_IS_SLOW
	jm_putF_3__hSOS(l_logUtil, l_THIS_IS_SLOW, this, jgetf_CONSTRUCTOR(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GitProcessHelper__new_0() int64 {
	GitProcessHelper__clinit()
	var this int64 = jnew(jcid_GitProcessHelper, jsize_GitProcessHelper)
	_ = this
	GitProcessHelper__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GitProcessHelper__m_trackedFiles_2__pSS(this int64, p_rootAsString int64, p_pathspec int64) int64 {
	var l_rootAsString int64 = p_rootAsString
	_ = l_rootAsString
	var l_pathspec int64 = p_pathspec
	_ = l_pathspec
	return jm_trackedFiles_3__hSSS(this, l_rootAsString, l_pathspec, jr_literal(&jls_d67d7ca93cb1, ".java"))
	return 0
	return 0
}
func GitProcessHelper__m_trackedFiles_3__pSSS(this int64, p_rootAsString int64, p_pathspec int64, p_suffix int64) int64 {
	var l_rootAsString int64 = p_rootAsString
	_ = l_rootAsString
	var l_pathspec int64 = p_pathspec
	_ = l_pathspec
	var l_suffix int64 = p_suffix
	_ = l_suffix
	var l_process int64 = jm_start_0(jm_redirectError_1__hU(ProcessBuilder__new_7(jgetf_GIT_COMMAND(GitProcessHelper__uget_trackedStrings(this)), jgetf_CHANGE_DIRECTORY_OPTION(GitProcessHelper__uget_trackedStrings(this)), l_rootAsString, jgetf_LIST_FILES_COMMAND(GitProcessHelper__uget_trackedStrings(this)), jgetf_SEP_BY_NULL_CHAR_INSTEAD_OF_NEW_LINE(GitProcessHelper__uget_trackedStrings(this)), jgetf_PATHSPEC_SEPARATOR(GitProcessHelper__uget_trackedStrings(this)), l_pathspec), jgetf_INHERIT(ProcessBuilder__sget_Redirect())))
	_ = l_process
	if (jexc != 0) {
		return 0
	}
	var l_output int64 = jm_readAllBytes_0(jm_getInputStream_0(l_process))
	_ = l_output
	if (jexc != 0) {
		return 0
	}
	var l_exitCode int64 = jm_waitFor_0(l_process)
	_ = l_exitCode
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_exitCode != 0))) {
		jthrow(IllegalStateException__new_1(jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_0fa5e9ac185e, "git ls-files failed for ")), l_rootAsString), jr_literal(&jls_fadc3eaa243d, " with exit code ")), l_exitCode))))
		if (jexc != 0) {
			return 0
		}
	}
	var l_files int64 = ArrayList__new_0()
	_ = l_files
	if (jexc != 0) {
		return 0
	}
	var l_start int64 = 0
	_ = l_start
	var l_relativePath int64 = 0
	_ = l_relativePath
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N78428 bool = true
		_ = jfirst_N78428
		for {
			if (!jfirst_N78428) {
				l_index = ji((l_index + 1))
			}
			jfirst_N78428 = false
			if (!jt(jb((l_index < jr_alen(l_output))))) {
				break
			}
			if jt(jb((jr_aget(l_output, l_index) == 0))) {
				l_relativePath = jr_newString1(l_output)
				if (jexc != 0) {
					break
				}
				if jt(jm_endsWith_1__hS(l_relativePath, l_suffix)) {
					jm_add_1__hS(l_files, l_relativePath)
					if (jexc != 0) {
						break
					}
				}
				l_start = ji((l_index + 1))
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_files
	return 0
	return 0
}
func GitProcessHelper__m_isTracked_1__pO(this int64, p_file int64) int64 {
	var l_file int64 = p_file
	_ = l_file
	for {
		var l_nativeFile int64 = AbFileNativeUtil__s_get_1__hO(l_file)
		_ = l_nativeFile
		if (jexc != 0) {
			break
		}
		var l_parentFile int64 = jm_getParentFile_0(l_nativeFile)
		_ = l_parentFile
		if (jexc != 0) {
			break
		}
		var l_process int64 = jm_start_0(jm_redirectErrorStream_1__hZ(ProcessBuilder__new_7(jgetf_GIT_COMMAND(GitProcessHelper__uget_trackedStrings(this)), jgetf_CHANGE_DIRECTORY_OPTION(GitProcessHelper__uget_trackedStrings(this)), jm_getPath_0(l_parentFile), jgetf_LIST_FILES_COMMAND(GitProcessHelper__uget_trackedStrings(this)), jgetf_ERROR_UNMATCH_OPTION(GitProcessHelper__uget_trackedStrings(this)), jgetf_PATHSPEC_SEPARATOR(GitProcessHelper__uget_trackedStrings(this)), jm_getName_0(l_nativeFile)), 1))
		_ = l_process
		if (jexc != 0) {
			break
		}
		jm_readAllBytes_0(jm_getInputStream_0(l_process))
		if (jexc != 0) {
			break
		}
		return jb((jm_waitFor_0(l_process) == 0))
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_f913935c046b int64 = 0
var jls_d67d7ca93cb1 int64 = 0
var jls_0fa5e9ac185e int64 = 0
var jls_fadc3eaa243d int64 = 0

