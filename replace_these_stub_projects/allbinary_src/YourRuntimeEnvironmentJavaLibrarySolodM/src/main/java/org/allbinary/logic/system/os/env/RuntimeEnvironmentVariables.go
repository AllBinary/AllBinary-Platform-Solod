// Generated Code Do Not Modify
// jpackage org.allbinary.logic.system.os.env
// jclass RuntimeEnvironmentVariables extends Object
// jfield RuntimeEnvironmentVariables logUtil commonStrings
var RuntimeEnvironmentVariables__sinit int64 = 0
func RuntimeEnvironmentVariables__clinit() int64 {
	if (RuntimeEnvironmentVariables__sinit != 0) {
		return 0
	}
	RuntimeEnvironmentVariables__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func RuntimeEnvironmentVariables__initFields(this int64) int64 {
	RuntimeEnvironmentVariables__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	RuntimeEnvironmentVariables__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func RuntimeEnvironmentVariables__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	RuntimeEnvironmentVariables__initFields(this)
	return 0
	return 0
}
func RuntimeEnvironmentVariables__new_0() int64 {
	RuntimeEnvironmentVariables__clinit()
	var this int64 = jnew(jcid_RuntimeEnvironmentVariables, jsize_RuntimeEnvironmentVariables)
	_ = this
	RuntimeEnvironmentVariables__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func RuntimeEnvironmentVariables__m_getTest1_0(this int64) int64 {
	return System__s_getProperty_1__hS(jr_literal(&jls_15cf39d4d2f9, "java.java.home"))
	return 0
	return 0
}
func RuntimeEnvironmentVariables__m_getVariable_1__pS(this int64, p_var int64) int64 {
	var l_var int64 = p_var
	_ = l_var
	var l_environmentVariables int64 = jm_get_0(this)
	_ = l_environmentVariables
	if (jexc != 0) {
		return 0
	}
	return jm_getProperty_1__hS(l_environmentVariables, l_var)
	return 0
	return 0
}
func RuntimeEnvironmentVariables__m_get_0(this int64) int64 {
	for {
		var l_process int64 = 0
		_ = l_process
		var l_environmentVariables int64 = Properties__new_0()
		_ = l_environmentVariables
		if (jexc != 0) {
			break
		}
		var l_operatingSystemInterface int64 = jm_getOperatingSystemInstance_0(OperatingSystemFactory__s_getInstance_0())
		_ = l_operatingSystemInterface
		if (jexc != 0) {
			break
		}
		var l_osName int64 = jm_getName_0(l_operatingSystemInterface)
		_ = l_osName
		if (jexc != 0) {
			break
		}
		var l_linuxCommand int64 = jr_literal(&jls_479727b7f8a4, "env")
		_ = l_linuxCommand
		var l_windowsCommand int64 = jr_literal(&jls_23d9f9309cdd, "cmd.exe /c set")
		_ = l_windowsCommand
		var l_solarisCommand int64 = l_linuxCommand
		_ = l_solarisCommand
		var l_operatingSystems int64 = OperatingSystems__s_getInstance_0()
		_ = l_operatingSystems
		if (jexc != 0) {
			break
		}
		if jt(jb((jm_compareTo_1__hS(l_osName, jgetf_LINUX(l_operatingSystems)) == 0))) {
			l_process = jm_exec_1__hS(Runtime__s_getRuntime_0(), l_linuxCommand)
			if (jexc != 0) {
				break
			}
		} else if jt(jb((jm_indexOf_1__hS(l_osName, jgetf_WINDOWS(l_operatingSystems)) >= 0))) {
			l_process = jm_exec_1__hS(Runtime__s_getRuntime_0(), l_windowsCommand)
			if (jexc != 0) {
				break
			}
		} else if jt(jb((jm_compareTo_1__hS(l_osName, jgetf_SOLARIS(l_operatingSystems)) == 0))) {
			l_process = jm_exec_1__hS(Runtime__s_getRuntime_0(), l_solarisCommand)
			if (jexc != 0) {
				break
			}
		} else {
			jthrow(Exception__new_0())
			if (jexc != 0) {
				break
			}
		}
		var l_processInputStreamReader int64 = InputStreamReader__new_1(jm_getInputStream_0(l_process))
		_ = l_processInputStreamReader
		if (jexc != 0) {
			break
		}
		var l_bufferedReader int64 = BufferedReader__new_1(l_processInputStreamReader)
		_ = l_bufferedReader
		if (jexc != 0) {
			break
		}
		var l_keyValuePair int64 = 0
		_ = l_keyValuePair
		for jt(jb(((jasg(&l_keyValuePair, jm_readLine_0(l_bufferedReader))) != 0))) {
			var l_index int64 = String__m_indexOfChar_1(l_keyValuePair, 61)
			_ = l_index
			if (jexc != 0) {
				break
			}
			var l_key int64 = jm_substring_2__hII(l_keyValuePair, 0, l_index)
			_ = l_key
			if (jexc != 0) {
				break
			}
			var l_value int64 = jm_substring_1__hI(l_keyValuePair, ji((l_index + 1)))
			_ = l_value
			if (jexc != 0) {
				break
			}
			jm_put_2__hSS(l_environmentVariables, l_key, l_value)
			if (jexc != 0) {
				break
			}
		}
		if (jexc != 0) {
			break
		}
		return l_environmentVariables
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_OSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(RuntimeEnvironmentVariables__uget_logUtil(this), jgetf_EXCEPTION(RuntimeEnvironmentVariables__uget_commonStrings(this)), this, jr_literal(&jls_bf4510ae7a07, "get()"), l_e)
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
func RuntimeEnvironmentVariables__m_getTempDir_0(this int64) int64 {
	for {
		return System__s_getProperty_1__hS(jr_literal(&jls_ecb6421d54dd, "java.io.tmpdir"))
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_OSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(RuntimeEnvironmentVariables__uget_logUtil(this), jgetf_EXCEPTION(RuntimeEnvironmentVariables__uget_commonStrings(this)), this, jr_literal(&jls_9a7de943f680, "getTempDir()"), l_e)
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
func RuntimeEnvironmentVariables__m_getLibraryPath_0(this int64) int64 {
	for {
		return System__s_getProperty_1__hS(jr_literal(&jls_169ef45df174, "java.library.path"))
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_OSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(RuntimeEnvironmentVariables__uget_logUtil(this), jgetf_EXCEPTION(RuntimeEnvironmentVariables__uget_commonStrings(this)), this, jr_literal(&jls_e9156dcb8e45, "getLibraryPath()"), l_e)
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
func RuntimeEnvironmentVariables__m_getClassPath_0(this int64) int64 {
	for {
		return System__s_getProperty_1__hS(jr_literal(&jls_f558ec744f29, "java.class.path"))
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_OSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(RuntimeEnvironmentVariables__uget_logUtil(this), jgetf_EXCEPTION(RuntimeEnvironmentVariables__uget_commonStrings(this)), this, jr_literal(&jls_89931b62c833, "getClassPath()"), l_e)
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
func RuntimeEnvironmentVariables__m_updateLibraryPath_1__pS(this int64, p_libPath int64) int64 {
	var l_libPath int64 = p_libPath
	_ = l_libPath
	for {
		var l_existingPath int64 = jm_getLibraryPath_0(this)
		_ = l_existingPath
		if (jexc != 0) {
			break
		}
		System__s_setProperty_2__hSS(jr_literal(&jls_169ef45df174, "java.library.path"), jr_concat(jr_concat(l_libPath, jr_literal(&jls_5d70ad090a95, ":")), l_existingPath))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_OSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(RuntimeEnvironmentVariables__uget_logUtil(this), jgetf_EXCEPTION(RuntimeEnvironmentVariables__uget_commonStrings(this)), this, jr_literal(&jls_410f23de9c08, "updateLibraryPath()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func RuntimeEnvironmentVariables__m_getUserHome_0(this int64) int64 {
	for {
		return System__s_getProperty_1__hS(jr_literal(&jls_07cffe8d6a5b, "user.home"))
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_OSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(RuntimeEnvironmentVariables__uget_logUtil(this), jgetf_EXCEPTION(RuntimeEnvironmentVariables__uget_commonStrings(this)), this, jr_literal(&jls_e576877c22b4, "getUserHome()"), l_e)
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
func RuntimeEnvironmentVariables__m_getUserDir_0(this int64) int64 {
	for {
		return System__s_getProperty_1__hS(jr_literal(&jls_89bba3d57767, "user.dir"))
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_OSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(RuntimeEnvironmentVariables__uget_logUtil(this), jgetf_EXCEPTION(RuntimeEnvironmentVariables__uget_commonStrings(this)), this, jr_literal(&jls_9d695f2d6837, "getUserDir()"), l_e)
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
func RuntimeEnvironmentVariables__m_set_0(this int64) int64 {
	for {
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_OSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(RuntimeEnvironmentVariables__uget_logUtil(this), jgetf_EXCEPTION(RuntimeEnvironmentVariables__uget_commonStrings(this)), this, jr_literal(&jls_bf4510ae7a07, "get()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func RuntimeEnvironmentVariables__m_setVariable_2__pSS(this int64, p_var int64, p_val int64) int64 {
	var l_var int64 = p_var
	_ = l_var
	var l_val int64 = p_val
	_ = l_val
	for {
		var l_process int64 = 0
		_ = l_process
		var l_operatingSystemInterface int64 = jm_getOperatingSystemInstance_0(OperatingSystemFactory__s_getInstance_0())
		_ = l_operatingSystemInterface
		if (jexc != 0) {
			break
		}
		var l_operatingSystems int64 = OperatingSystems__s_getInstance_0()
		_ = l_operatingSystems
		if (jexc != 0) {
			break
		}
		var l_osName int64 = jm_getName_0(l_operatingSystemInterface)
		_ = l_osName
		if (jexc != 0) {
			break
		}
		var l_windowsCommand int64 = jr_concat(jr_concat(jr_concat(jr_literal(&jls_23d9f9309cdd, "cmd.exe /c set"), l_var), jr_literal(&jls_5092420e388b, "=")), l_val)
		_ = l_windowsCommand
		if jt(jb((jm_compareTo_1__hS(l_osName, jgetf_LINUX(l_operatingSystems)) == 0))) {
			jthrow(Exception__new_0())
			if (jexc != 0) {
				break
			}
		} else if jt(jb((jm_indexOf_1__hS(l_osName, jgetf_WINDOWS(l_operatingSystems)) >= 0))) {
			l_process = jm_exec_1__hS(Runtime__s_getRuntime_0(), l_windowsCommand)
			if (jexc != 0) {
				break
			}
		} else if jt(jb((jm_compareTo_1__hS(l_osName, jgetf_SOLARIS(l_operatingSystems)) == 0))) {
			jthrow(Exception__new_0())
			if (jexc != 0) {
				break
			}
		} else {
			jthrow(Exception__new_0())
			if (jexc != 0) {
				break
			}
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_OSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(RuntimeEnvironmentVariables__uget_logUtil(this), jgetf_EXCEPTION(RuntimeEnvironmentVariables__uget_commonStrings(this)), this, jr_literal(&jls_8aa5abfb5078, "setVariable()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_15cf39d4d2f9 int64 = 0
var jls_479727b7f8a4 int64 = 0
var jls_23d9f9309cdd int64 = 0
var jls_bf4510ae7a07 int64 = 0
var jls_ecb6421d54dd int64 = 0
var jls_9a7de943f680 int64 = 0
var jls_169ef45df174 int64 = 0
var jls_e9156dcb8e45 int64 = 0
var jls_f558ec744f29 int64 = 0
var jls_89931b62c833 int64 = 0
var jls_5d70ad090a95 int64 = 0
var jls_410f23de9c08 int64 = 0
var jls_07cffe8d6a5b int64 = 0
var jls_e576877c22b4 int64 = 0
var jls_89bba3d57767 int64 = 0
var jls_9d695f2d6837 int64 = 0
var jls_5092420e388b int64 = 0
var jls_8aa5abfb5078 int64 = 0

