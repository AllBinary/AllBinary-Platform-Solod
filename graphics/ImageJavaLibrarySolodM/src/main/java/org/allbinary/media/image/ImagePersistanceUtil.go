//
// * 
// * To change this license header, choose License Headers in Project Properties. 
// * To change this template file, choose Tools | Templates 
// * and open the template in the editor.  
// 
// Generated Code Do Not Modify
// jpackage org.allbinary.media.image
// jclass ImagePersistanceUtil extends Object
// jfield ImagePersistanceUtil logUtil commonStrings
var ImagePersistanceUtil__sinit int64 = 0
var ImagePersistanceUtil__sv_instance int64 = 0
func ImagePersistanceUtil__sget_instance() int64 {
	ImagePersistanceUtil__clinit()
	return ImagePersistanceUtil__sv_instance
	return 0
}
func ImagePersistanceUtil__sset_instance(v int64) int64 {
	ImagePersistanceUtil__clinit()
	ImagePersistanceUtil__sv_instance = v
	return v
	return 0
}
func ImagePersistanceUtil__clinit() int64 {
	if (ImagePersistanceUtil__sinit != 0) {
		return 0
	}
	ImagePersistanceUtil__sinit = 1
	Object__clinit()
	ImagePersistanceUtil__sv_instance = ImagePersistanceUtil__new_0()
	return 0
	return 0
}
func ImagePersistanceUtil__initFields(this int64) int64 {
	ImagePersistanceUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	ImagePersistanceUtil__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImagePersistanceUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return ImagePersistanceUtil__initFields(this)
	return 0
}
func ImagePersistanceUtil__new_0() int64 {
	ImagePersistanceUtil__clinit()
	var this int64 = jnew(jcid_ImagePersistanceUtil, jsize_ImagePersistanceUtil)
	_ = this
	ImagePersistanceUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ImagePersistanceUtil__s_getInstance_0() int64 {
	ImagePersistanceUtil__clinit()
	return ImagePersistanceUtil__sget_instance()
	return 0
	return 0
}
func ImagePersistanceUtil__m_saveWithBatik_2__pOO(this int64, p_file int64, p_bufferedImage int64) int64 {
	var l_file int64 = p_file
	_ = l_file
	var l_bufferedImage int64 = p_bufferedImage
	_ = l_bufferedImage
	var l_batikPNGImageWriter int64 = PNGImageWriter__new_0()
	_ = l_batikPNGImageWriter
	if (jexc != 0) {
		return 0
	}
	var l_fileOutputStream int64 = AbFileOutputStream__s_createFromAbFile_1__hO(l_file)
	_ = l_fileOutputStream
	if (jexc != 0) {
		return 0
	}
	for {
		jm_writeImage_2__hOO(l_batikPNGImageWriter, l_bufferedImage, l_fileOutputStream)
		if (jexc != 0) {
			break
		}
		break
	}
	{
		var jsave_N69321 int64 = jexc
		_ = jsave_N69321
		jexc = 0
		jm_flush_0(l_fileOutputStream)
		if (jexc != 0) {
			return 0
		}
		jm_close_1__hO(StreamUtil__s_getInstance_0(), l_fileOutputStream)
		if (jexc != 0) {
			return 0
		}
		if (jexc == 0) {
			jexc = jsave_N69321
		}
	}
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(ImagePersistanceUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_815090e8c8fd, "Wrote Image: "), jm_getAbsolutePath_0(l_file)), this, jgetf_SAVE(ImagePersistanceUtil__uget_commonStrings(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImagePersistanceUtil__m_saveWithImageIO_2__pSO(this int64, p_filePath int64, p_bufferedImage int64) int64 {
	var l_filePath int64 = p_filePath
	_ = l_filePath
	var l_bufferedImage int64 = p_bufferedImage
	_ = l_bufferedImage
	jm_saveWithImageIO_2__hOO(this, File__new_1(l_filePath), l_bufferedImage)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImagePersistanceUtil__m_saveWithImageIO_2__pOO(this int64, p_file int64, p_bufferedImage int64) int64 {
	var l_file int64 = p_file
	_ = l_file
	var l_bufferedImage int64 = p_bufferedImage
	_ = l_bufferedImage
	var l_writer int64 = 0
	_ = l_writer
	var l_ios int64 = 0
	_ = l_ios
	for {
		var l_iter int64 = ImageIO__s_getImageWritersByFormatName_1__hS(jr_literal(&jls_fd4af4cf6528, "jpeg"))
		_ = l_iter
		if (jexc != 0) {
			break
		}
		if jt(jnot(jm_hasNext_0(l_iter))) {
			jm_putF_3__hSOS(ImagePersistanceUtil__uget_logUtil(this), jr_literal(&jls_b622ffa69fa4, "Unable to save image to jpeg file type."), this, jgetf_SAVE(ImagePersistanceUtil__uget_commonStrings(this)))
			if (jexc != 0) {
				break
			}
			return 0
		}
		l_writer = jm_next_0(l_iter)
		if (jexc != 0) {
			break
		}
		l_ios = ImageIO__s_createImageOutputStream_1__hO(l_file)
		if (jexc != 0) {
			break
		}
		jm_setOutput_1__hO(l_writer, l_ios)
		if (jexc != 0) {
			break
		}
		var l_iwp int64 = jm_getDefaultWriteParam_0(l_writer)
		_ = l_iwp
		if (jexc != 0) {
			break
		}
		jm_setCompressionMode_1__hU(l_iwp, ImageWriteParam__sget_MODE_EXPLICIT())
		if (jexc != 0) {
			break
		}
		jm_setCompressionQuality_1__hD(l_iwp, jd(0.95))
		if (jexc != 0) {
			break
		}
		jm_write_3__hNOO(l_writer, 0, IIOImage__new_3(l_bufferedImage, 0, 0), l_iwp)
		if (jexc != 0) {
			break
		}
		jm_putF_3__hSOS(ImagePersistanceUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_815090e8c8fd, "Wrote Image: "), jm_getAbsolutePath_0(l_file)), this, jgetf_SAVE(ImagePersistanceUtil__uget_commonStrings(this)))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(ImagePersistanceUtil__uget_logUtil(this), jgetf_EXCEPTION(ImagePersistanceUtil__uget_commonStrings(this)), this, jgetf_SAVE(ImagePersistanceUtil__uget_commonStrings(this)), l_e)
		if (jexc != 0) {
			return 0
		}
	}
	{
		var jsave_N69786 int64 = jexc
		_ = jsave_N69786
		jexc = 0
		for {
			if jt(jb((l_ios != 0))) {
				jm_flush_0(l_ios)
				if (jexc != 0) {
					break
				}
				for {
					if jt(jb((l_ios != 0))) {
						jm_putF_3__hSOS(ImagePersistanceUtil__uget_logUtil(this), jm_toString_0(l_ios), l_ios, jgetf_CLOSE(ImagePersistanceUtil__uget_commonStrings(this)))
						if (jexc != 0) {
							break
						}
						jm_close_0(l_ios)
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
					jm_put_4__hSOSU(ImagePersistanceUtil__uget_logUtil(this), jgetf_EXCEPTION(ImagePersistanceUtil__uget_commonStrings(this)), l_ios, jgetf_CLOSE(ImagePersistanceUtil__uget_commonStrings(this)), l_e)
					if (jexc != 0) {
						break
					}
				}
				if (jexc != 0) {
					break
				}
			}
			if jt(jb((l_writer != 0))) {
				jm_dispose_0(l_writer)
				if (jexc != 0) {
					break
				}
			}
			break
		}
		if ((jexc != 0) && (jr_catch(jcid_IOException))) {
			var l_e2 int64 = jexc
			_ = l_e2
			jexc = 0
			jm_put_4__hSOSU(ImagePersistanceUtil__uget_logUtil(this), jgetf_EXCEPTION(ImagePersistanceUtil__uget_commonStrings(this)), this, jgetf_SAVE(ImagePersistanceUtil__uget_commonStrings(this)), l_e2)
			if (jexc != 0) {
				return 0
			}
		}
		if (jexc != 0) {
			return 0
		}
		if (jexc == 0) {
			jexc = jsave_N69786
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_815090e8c8fd int64 = 0
var jls_fd4af4cf6528 int64 = 0
var jls_b622ffa69fa4 int64 = 0

