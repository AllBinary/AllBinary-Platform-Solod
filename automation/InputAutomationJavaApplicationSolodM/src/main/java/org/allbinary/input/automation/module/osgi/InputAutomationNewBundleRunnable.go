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
// jpackage org.allbinary.input.automation.module.osgi
// jclass InputAutomationNewBundleRunnable extends Object implements RunnableInterface
// jfield InputAutomationNewBundleRunnable logUtil commonStrings inputAutomationBundleActivator running fileBasicArrayList
var InputAutomationNewBundleRunnable__sinit int64 = 0
var InputAutomationNewBundleRunnable__sv_FILE int64 = 0
func InputAutomationNewBundleRunnable__sget_FILE() int64 {
	InputAutomationNewBundleRunnable__clinit()
	return InputAutomationNewBundleRunnable__sv_FILE
	return 0
}
func InputAutomationNewBundleRunnable__sset_FILE(v int64) int64 {
	InputAutomationNewBundleRunnable__clinit()
	InputAutomationNewBundleRunnable__sv_FILE = v
	return v
	return 0
}
var InputAutomationNewBundleRunnable__sv_JAR_DIR_PROP int64 = 0
func InputAutomationNewBundleRunnable__sget_JAR_DIR_PROP() int64 {
	InputAutomationNewBundleRunnable__clinit()
	return InputAutomationNewBundleRunnable__sv_JAR_DIR_PROP
	return 0
}
func InputAutomationNewBundleRunnable__sset_JAR_DIR_PROP(v int64) int64 {
	InputAutomationNewBundleRunnable__clinit()
	InputAutomationNewBundleRunnable__sv_JAR_DIR_PROP = v
	return v
	return 0
}
var InputAutomationNewBundleRunnable__sv_INPUT_AUTMATION_MODULE_BUNDLE_JAR_PATH int64 = 0
func InputAutomationNewBundleRunnable__sget_INPUT_AUTMATION_MODULE_BUNDLE_JAR_PATH() int64 {
	InputAutomationNewBundleRunnable__clinit()
	return InputAutomationNewBundleRunnable__sv_INPUT_AUTMATION_MODULE_BUNDLE_JAR_PATH
	return 0
}
func InputAutomationNewBundleRunnable__sset_INPUT_AUTMATION_MODULE_BUNDLE_JAR_PATH(v int64) int64 {
	InputAutomationNewBundleRunnable__clinit()
	InputAutomationNewBundleRunnable__sv_INPUT_AUTMATION_MODULE_BUNDLE_JAR_PATH = v
	return v
	return 0
}
var InputAutomationNewBundleRunnable__sv_MODULES_START_LEVEL int64 = 0
func InputAutomationNewBundleRunnable__sget_MODULES_START_LEVEL() int64 {
	InputAutomationNewBundleRunnable__clinit()
	return InputAutomationNewBundleRunnable__sv_MODULES_START_LEVEL
	return 0
}
func InputAutomationNewBundleRunnable__sset_MODULES_START_LEVEL(v int64) int64 {
	InputAutomationNewBundleRunnable__clinit()
	InputAutomationNewBundleRunnable__sv_MODULES_START_LEVEL = v
	return v
	return 0
}
func InputAutomationNewBundleRunnable__clinit() int64 {
	if (InputAutomationNewBundleRunnable__sinit != 0) {
		return 0
	}
	InputAutomationNewBundleRunnable__sinit = 1
	Object__clinit()
	InputAutomationNewBundleRunnable__sv_FILE = jr_literal(&jls_d695052ecc9b, "file:")
	InputAutomationNewBundleRunnable__sv_JAR_DIR_PROP = jr_literal(&jls_04cf2b9e07c6, "org.knopflerfish.gosg.jars")
	InputAutomationNewBundleRunnable__sv_INPUT_AUTMATION_MODULE_BUNDLE_JAR_PATH = jr_literal(&jls_666710555e16, "ia/auto")
	InputAutomationNewBundleRunnable__sv_MODULES_START_LEVEL = 8
	return 0
	return 0
}
func InputAutomationNewBundleRunnable__initFields(this int64) int64 {
	InputAutomationNewBundleRunnable__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	InputAutomationNewBundleRunnable__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InputAutomationNewBundleRunnable__init_1(this int64, p_inputAutomationBundleActivator int64) int64 {
	var l_inputAutomationBundleActivator int64 = p_inputAutomationBundleActivator
	_ = l_inputAutomationBundleActivator
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InputAutomationNewBundleRunnable__initFields(this)
	InputAutomationNewBundleRunnable__uset_inputAutomationBundleActivator(this, l_inputAutomationBundleActivator)
	InputAutomationNewBundleRunnable__uset_fileBasicArrayList(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InputAutomationNewBundleRunnable__new_1(p_inputAutomationBundleActivator int64) int64 {
	InputAutomationNewBundleRunnable__clinit()
	var this int64 = jnew(jcid_InputAutomationNewBundleRunnable, jsize_InputAutomationNewBundleRunnable)
	_ = this
	InputAutomationNewBundleRunnable__init_1(this, p_inputAutomationBundleActivator)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InputAutomationNewBundleRunnable__m_setThread_1__pO(this int64, p_thread int64) int64 {
	var l_thread int64 = p_thread
	_ = l_thread
	return 0
	return 0
}
func InputAutomationNewBundleRunnable__m_isRunning_0(this int64) int64 {
	return InputAutomationNewBundleRunnable__uget_running(this)
	return 0
	return 0
}
func InputAutomationNewBundleRunnable__m_setRunning_1__pZ(this int64, p_running int64) int64 {
	var l_running int64 = p_running
	_ = l_running
	InputAutomationNewBundleRunnable__uset_running(this, l_running)
	return 0
	return 0
}
func InputAutomationNewBundleRunnable__m_updateModules_0(this int64) int64 {
	jm_putF_3__hSOS(InputAutomationNewBundleRunnable__uget_logUtil(this), jgetf_START(InputAutomationNewBundleRunnable__uget_commonStrings(this)), this, jr_literal(&jls_4fb937dd8867, "updateModules"))
	if (jexc != 0) {
		return 0
	}
	var l_list int64 = jm_findNewModules_0(this)
	_ = l_list
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_list)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	var l_bundle int64 = 0
	_ = l_bundle
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N73647 bool = true
		_ = jfirst_N73647
		for {
			if (!jfirst_N73647) {
				l_index = ji((l_index + 1))
			}
			jfirst_N73647 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			l_bundle = jm_install_1__hO(this, jm_get_1__hI(l_list, l_index))
			if (jexc != 0) {
				break
			}
			if jt(jb((l_bundle != 0))) {
				jm_start_1__hI(l_bundle, InputAutomationNewBundleRunnable__sget_MODULES_START_LEVEL())
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InputAutomationNewBundleRunnable__m_getAllJarSymbolicNameHashMap_0(this int64) int64 {
	jm_putF_3__hSOS(InputAutomationNewBundleRunnable__uget_logUtil(this), jgetf_START(InputAutomationNewBundleRunnable__uget_commonStrings(this)), this, jr_literal(&jls_35bfea1801a5, "getAllJarSymbolicNameHashMap"))
	if (jexc != 0) {
		return 0
	}
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	var l_jarFileBasicArrayList int64 = jm_getJarModuleFileBasicArrayList_0(this)
	_ = l_jarFileBasicArrayList
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(InputAutomationNewBundleRunnable__uget_logUtil(this), jr_concat(jr_literal(&jls_35e2187f6e9c, "Jar Module Files: "), jr_strOf(l_jarFileBasicArrayList)), this, jr_literal(&jls_35bfea1801a5, "getAllJarSymbolicNameHashMap"))
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_jarFileBasicArrayList)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	var l_file int64 = 0
	_ = l_file
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N74175 bool = true
		_ = jfirst_N74175
		for {
			if (!jfirst_N74175) {
				l_index = ji((l_index + 1))
			}
			jfirst_N74175 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			l_file = jm_get_1__hI(l_jarFileBasicArrayList, l_index)
			if (jexc != 0) {
				break
			}
			if jt(jnot(jm_isDirectory_0(l_file))) {
				var l_fileInputStream int64 = FileInputStream__new_1(l_file)
				_ = l_fileInputStream
				if (jexc != 0) {
					break
				}
				var l_jarInputStream int64 = JarInputStream__new_1(l_fileInputStream)
				_ = l_jarInputStream
				if (jexc != 0) {
					break
				}
				var l_manifest int64 = jm_getManifest_0(l_jarInputStream)
				_ = l_manifest
				if (jexc != 0) {
					break
				}
				if jt(jb((l_manifest == 0))) {
				} else {
					var l_symbolicName int64 = jm_getValue_1__hS(jm_getMainAttributes_0(l_manifest), Constants__sget_BUNDLE_SYMBOLICNAME())
					_ = l_symbolicName
					if (jexc != 0) {
						break
					}
					if jt(jb((l_symbolicName != 0))) {
						jm_put_2__hSO(l_hashMap, l_symbolicName, URL__new_1(jr_concat(InputAutomationNewBundleRunnable__sget_FILE(), jm_getAbsolutePath_0(l_file))))
						if (jexc != 0) {
							break
						}
					}
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_hashMap
	return 0
	return 0
}
func InputAutomationNewBundleRunnable__m_getJarModuleFileBasicArrayList_0(this int64) int64 {
	jm_putF_3__hSOS(InputAutomationNewBundleRunnable__uget_logUtil(this), jgetf_START(InputAutomationNewBundleRunnable__uget_commonStrings(this)), this, jr_literal(&jls_a60a33fe75e2, "getJarModuleFileBasicArrayList"))
	if (jexc != 0) {
		return 0
	}
	var l_baseJarPath int64 = System__s_getProperty_1__hS(InputAutomationNewBundleRunnable__uget_JAR_DIR_PROP(this))
	_ = l_baseJarPath
	if (jexc != 0) {
		return 0
	}
	if jt(jm_startsWith_1__hS(l_baseJarPath, InputAutomationNewBundleRunnable__sget_FILE())) {
		l_baseJarPath = jm_substring_1__hI(l_baseJarPath, jm_length_0(InputAutomationNewBundleRunnable__sget_FILE()))
		if (jexc != 0) {
			return 0
		}
	}
	var l_jarFileFilter int64 = BasicFileFilterUtil__s_getInstance_1__hS(jr_literal(&jls_8f540f1286f1, ".jar"))
	_ = l_jarFileFilter
	if (jexc != 0) {
		return 0
	}
	var l_path int64 = jr_concat(l_baseJarPath, InputAutomationNewBundleRunnable__sget_INPUT_AUTMATION_MODULE_BUNDLE_JAR_PATH())
	_ = l_path
	jm_putF_3__hSOS(InputAutomationNewBundleRunnable__uget_logUtil(this), jr_concat(jr_literal(&jls_693fb6a99661, "Path: "), l_path), this, jr_literal(&jls_a60a33fe75e2, "getJarModuleFileBasicArrayList"))
	if (jexc != 0) {
		return 0
	}
	var l_file int64 = File__new_1(l_path)
	_ = l_file
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(InputAutomationNewBundleRunnable__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jr_literal(&jls_76a51e7b722f, "File: "), jm_getAbsolutePath_0(l_file)), jr_literal(&jls_20fb391aa820, " isDirectory: ")), jr_strOfBool(jm_isDirectory_0(l_file))), this, jr_literal(&jls_a60a33fe75e2, "getJarModuleFileBasicArrayList"))
	if (jexc != 0) {
		return 0
	}
	return jm_search_2__hOU(SubDirectory__s_getInstance_0(), l_jarFileFilter, FileWrapperUtil__s_wrapFile_1__hO(l_file))
	return 0
	return 0
}
func InputAutomationNewBundleRunnable__m_getInstalledJarSymbolicNameBasicArrayList_0(this int64) int64 {
	jm_putF_3__hSOS(InputAutomationNewBundleRunnable__uget_logUtil(this), jgetf_START(InputAutomationNewBundleRunnable__uget_commonStrings(this)), this, jr_literal(&jls_fb70c99fbf81, "getInstalledJarSymbolicNameBasicArrayList"))
	if (jexc != 0) {
		return 0
	}
	var l_vector int64 = BasicArrayListD__new_0()
	_ = l_vector
	if (jexc != 0) {
		return 0
	}
	var l_bundleContext int64 = InputAutomationBundleActivator__s_getBundleContext_0()
	_ = l_bundleContext
	if (jexc != 0) {
		return 0
	}
	var l_bundleArray int64 = jm_getBundles_0(l_bundleContext)
	_ = l_bundleArray
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_bundleArray != 0))) {
		jm_putF_3__hSOS(InputAutomationNewBundleRunnable__uget_logUtil(this), jr_concat(jr_literal(&jls_15c1084910a2, "bundleArray: "), jr_strOfLong(jr_alen(l_bundleArray))), this, jr_literal(&jls_c652e91b401a, "getInputAutomationModuleServices"))
		if (jexc != 0) {
			return 0
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N75623 bool = true
			_ = jfirst_N75623
			for {
				if (!jfirst_N75623) {
					l_index = ji((l_index + 1))
				}
				jfirst_N75623 = false
				if (!jt(jb((l_index < jr_alen(l_bundleArray))))) {
					break
				}
				var l_bundle int64 = jr_aget(l_bundleArray, l_index)
				_ = l_bundle
				if (jexc != 0) {
					break
				}
				jm_add_1__hS(l_vector, jm_getSymbolicName_0(l_bundle))
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			return 0
		}
	}
	return l_vector
	return 0
	return 0
}
func InputAutomationNewBundleRunnable__m_isInstalled_1__pS(this int64, p_symbolicName int64) int64 {
	var l_symbolicName int64 = p_symbolicName
	_ = l_symbolicName
	jm_putF_3__hSOS(InputAutomationNewBundleRunnable__uget_logUtil(this), jr_concat(jgetf_START(CommonLabels__s_getInstance_0()), l_symbolicName), this, jr_literal(&jls_d4d33823b93f, "isInstalled"))
	if (jexc != 0) {
		return 0
	}
	var l_list int64 = jm_getInstalledJarSymbolicNameBasicArrayList_0(this)
	_ = l_list
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_list)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	var l_nextSymbolicName int64 = 0
	_ = l_nextSymbolicName
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N76035 bool = true
		_ = jfirst_N76035
		for {
			if (!jfirst_N76035) {
				l_index = ji((l_index + 1))
			}
			jfirst_N76035 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			l_nextSymbolicName = jm_get_1__hI(l_list, l_index)
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_compareTo_1__hS(l_nextSymbolicName, l_symbolicName) == 0))) {
				return 1
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
	return 0
}
func InputAutomationNewBundleRunnable__m_findNewModules_0(this int64) int64 {
	jm_putF_3__hSOS(InputAutomationNewBundleRunnable__uget_logUtil(this), jgetf_START(InputAutomationNewBundleRunnable__uget_commonStrings(this)), this, jr_literal(&jls_259738c37822, "findNewModules"))
	if (jexc != 0) {
		return 0
	}
	var l_vector int64 = BasicArrayListD__new_0()
	_ = l_vector
	if (jexc != 0) {
		return 0
	}
	var l_hashMap int64 = jm_getAllJarSymbolicNameHashMap_0(this)
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(InputAutomationNewBundleRunnable__uget_logUtil(this), jr_concat(jr_literal(&jls_ed523e40d163, "All: "), jr_strOf(l_hashMap)), this, jr_literal(&jls_259738c37822, "findNewModules"))
	if (jexc != 0) {
		return 0
	}
	var l_set int64 = jm_keySet_0(l_hashMap)
	_ = l_set
	if (jexc != 0) {
		return 0
	}
	var l_symbolicNameArray int64 = jm_toArray_0(l_set)
	_ = l_symbolicNameArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jr_alen(l_symbolicNameArray)
	_ = l_size
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N76608 bool = true
		_ = jfirst_N76608
		for {
			if (!jfirst_N76608) {
				l_index = ji((l_index + 1))
			}
			jfirst_N76608 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_symbolicName int64 = jr_aget(l_symbolicNameArray, l_index)
			_ = l_symbolicName
			if (jexc != 0) {
				break
			}
			if jt(jnot(jm_isInstalled_1__hS(this, l_symbolicName))) {
				jm_add_1__hU(l_vector, jm_get_1__hS(l_hashMap, l_symbolicName))
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_vector
	return 0
	return 0
}
func InputAutomationNewBundleRunnable__m_install_1__pO(this int64, p_url int64) int64 {
	var l_url int64 = p_url
	_ = l_url
	jm_putF_3__hSOS(InputAutomationNewBundleRunnable__uget_logUtil(this), jr_concat(jgetf_START(CommonLabels__s_getInstance_0()), jr_strOf(l_url)), this, jr_literal(&jls_64c129b5e494, "install"))
	if (jexc != 0) {
		return 0
	}
	var l_bundleContext int64 = InputAutomationBundleActivator__s_getBundleContext_0()
	_ = l_bundleContext
	if (jexc != 0) {
		return 0
	}
	return jm_installBundle_1__hS(l_bundleContext, jm_toString_0(l_url))
	return 0
	return 0
}
func InputAutomationNewBundleRunnable__m_run_0(this int64) int64 {
	for {
		jm_putF_3__hSOS(InputAutomationNewBundleRunnable__uget_logUtil(this), jgetf_START(InputAutomationNewBundleRunnable__uget_commonStrings(this)), this, jgetf_RUN(InputAutomationNewBundleRunnable__uget_commonStrings(this)))
		if (jexc != 0) {
			break
		}
		jm_setRunning_1__hZ(this, 1)
		if (jexc != 0) {
			break
		}
		var l_timeHelper int64 = TimeDelayHelper__new_1(1000)
		_ = l_timeHelper
		if (jexc != 0) {
			break
		}
		for jt(jm_isRunning_0(this)) {
			jm_setStartTimeTNT_0(l_timeHelper)
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(InputAutomationNewBundleRunnable__uget_logUtil(this), jr_concat(jgetf_ELAPSED(CommonLabels__s_getInstance_0()), jr_strOfLong(jm_getElapsedTNT_0(l_timeHelper))), this, jgetf_RUN(InputAutomationNewBundleRunnable__uget_commonStrings(this)))
			if (jexc != 0) {
				break
			}
			jm_updateModules_0(this)
			if (jexc != 0) {
				break
			}
			break
		}
		if (jexc != 0) {
			break
		}
		jm_putF_3__hSOS(InputAutomationNewBundleRunnable__uget_logUtil(this), jgetf_END(InputAutomationNewBundleRunnable__uget_commonStrings(this)), this, jgetf_RUN(InputAutomationNewBundleRunnable__uget_commonStrings(this)))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(InputAutomationNewBundleRunnable__uget_logUtil(this), jgetf_EXCEPTION(InputAutomationNewBundleRunnable__uget_commonStrings(this)), this, jgetf_RUN(InputAutomationNewBundleRunnable__uget_commonStrings(this)), l_e)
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
var jls_d695052ecc9b int64 = 0
var jls_04cf2b9e07c6 int64 = 0
var jls_666710555e16 int64 = 0
var jls_4fb937dd8867 int64 = 0
var jls_35bfea1801a5 int64 = 0
var jls_35e2187f6e9c int64 = 0
var jls_a60a33fe75e2 int64 = 0
var jls_8f540f1286f1 int64 = 0
var jls_693fb6a99661 int64 = 0
var jls_76a51e7b722f int64 = 0
var jls_20fb391aa820 int64 = 0
var jls_fb70c99fbf81 int64 = 0
var jls_15c1084910a2 int64 = 0
var jls_c652e91b401a int64 = 0
var jls_d4d33823b93f int64 = 0
var jls_259738c37822 int64 = 0
var jls_ed523e40d163 int64 = 0
var jls_64c129b5e494 int64 = 0

