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
// jpackage org.allbinary.media.image
// jclass ImageUnifierUtil extends Object
// jfield ImageUnifierUtil logUtil imageUtil
var ImageUnifierUtil__sinit int64 = 0
var ImageUnifierUtil__sv_instance int64 = 0
func ImageUnifierUtil__sget_instance() int64 {
	ImageUnifierUtil__clinit()
	return ImageUnifierUtil__sv_instance
	return 0
}
func ImageUnifierUtil__sset_instance(v int64) int64 {
	ImageUnifierUtil__clinit()
	ImageUnifierUtil__sv_instance = v
	return v
	return 0
}
func ImageUnifierUtil__clinit() int64 {
	if (ImageUnifierUtil__sinit != 0) {
		return 0
	}
	ImageUnifierUtil__sinit = 1
	Object__clinit()
	ImageUnifierUtil__sv_instance = ImageUnifierUtil__new_0()
	return 0
	return 0
}
func ImageUnifierUtil__initFields(this int64) int64 {
	ImageUnifierUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	ImageUnifierUtil__uset_imageUtil(this, ImageUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageUnifierUtil__s_getInstance_0() int64 {
	ImageUnifierUtil__clinit()
	return ImageUnifierUtil__sget_instance()
	return 0
	return 0
}
func ImageUnifierUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ImageUnifierUtil__initFields(this)
	return 0
	return 0
}
func ImageUnifierUtil__new_0() int64 {
	ImageUnifierUtil__clinit()
	var this int64 = jnew(jcid_ImageUnifierUtil, jsize_ImageUnifierUtil)
	_ = this
	ImageUnifierUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ImageUnifierUtil__m_getDefaultConfiguration_0(this int64) int64 {
	var l_ge int64 = GraphicsEnvironment__s_getLocalGraphicsEnvironment_0()
	_ = l_ge
	if (jexc != 0) {
		return 0
	}
	var l_gd int64 = jm_getDefaultScreenDevice_0(l_ge)
	_ = l_gd
	if (jexc != 0) {
		return 0
	}
	return jm_getDefaultConfiguration_0(l_gd)
	return 0
	return 0
}
func ImageUnifierUtil__m_getImage_2__pAO(this int64, p_bufferedImageArray int64, p_imageUnifierProperties int64) int64 {
	var l_bufferedImageArray int64 = p_bufferedImageArray
	_ = l_bufferedImageArray
	var l_imageUnifierProperties int64 = p_imageUnifierProperties
	_ = l_imageUnifierProperties
	var l_newBufferedImage int64 = jm_create_2__hII(ImageUnifierUtil__uget_imageUtil(this), jm_getWidth_0(l_imageUnifierProperties), jm_getHeight_0(l_imageUnifierProperties))
	_ = l_newBufferedImage
	if (jexc != 0) {
		return 0
	}
	var l_commonLabels int64 = CommonLabels__s_getInstance_0()
	_ = l_commonLabels
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(ImageUnifierUtil__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jr_concat(jr_literal(&jls_c02613cd0ebe, "Setting Image - "), jgetf_WIDTH_LABEL(l_commonLabels)), jr_strOf(jm_getWidth_0(l_newBufferedImage))), jgetf_HEIGHT_LABEL(l_commonLabels)), jr_strOf(jm_getHeight_0(l_newBufferedImage))), this, jr_literal(&jls_ec437a5c98b1, "getImage"))
	if (jexc != 0) {
		return 0
	}
	var l_g int64 = jm_createGraphics_0(l_newBufferedImage)
	_ = l_g
	if (jexc != 0) {
		return 0
	}
	var l_columnIndex int64 = 0
	_ = l_columnIndex
	var l_rowIndex int64 = 0
	_ = l_rowIndex
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N69965 bool = true
		_ = jfirst_N69965
		for {
			if (!jfirst_N69965) {
				l_index = ji((l_index + 1))
			}
			jfirst_N69965 = false
			if (!jt(jb((l_index < jr_alen(l_bufferedImageArray))))) {
				break
			}
			var l_x int64 = ji((jm_intValue_0(jm_getWidth_0(jm_getImageUnifierCell_0(l_imageUnifierProperties))) * jr_postinc(&l_columnIndex)))
			_ = l_x
			if (jexc != 0) {
				break
			}
			var l_y int64 = ji((jm_intValue_0(jm_getHeight_0(jm_getImageUnifierCell_0(l_imageUnifierProperties))) * l_rowIndex))
			_ = l_y
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(ImageUnifierUtil__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jr_concat(jr_concat(jr_literal(&jls_721eb00a36c2, "Adding Image: "), jr_strOfLong(l_index)), jr_literal(&jls_693e04b08d5d, " x: ")), jr_strOfLong(l_x)), jr_literal(&jls_887281b2c57f, " y: ")), jr_strOfLong(l_y)), this, jr_literal(&jls_ec437a5c98b1, "getImage"))
			if (jexc != 0) {
				break
			}
			jm_drawImage_6__hOIIIIN(l_g, jr_aget(l_bufferedImageArray, l_index), l_x, l_y, jm_intValue_0(jm_getWidth_0(jm_getImageUnifierCell_0(l_imageUnifierProperties))), jm_intValue_0(jm_getHeight_0(jm_getImageUnifierCell_0(l_imageUnifierProperties))), 0)
			if (jexc != 0) {
				break
			}
			var l_totalColumnsMinusOne int64 = (ji((jm_intValue_0(jm_getColumns_0(l_imageUnifierProperties)) - 1)))
			_ = l_totalColumnsMinusOne
			if (jexc != 0) {
				break
			}
			if jt(jb((l_columnIndex > l_totalColumnsMinusOne))) {
				l_rowIndex = ji((l_rowIndex + 1))
				l_columnIndex = 0
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	jm_dispose_0(l_g)
	if (jexc != 0) {
		return 0
	}
	return l_newBufferedImage
	return 0
	return 0
}
var jls_c02613cd0ebe int64 = 0
var jls_ec437a5c98b1 int64 = 0
var jls_721eb00a36c2 int64 = 0
var jls_693e04b08d5d int64 = 0
var jls_887281b2c57f int64 = 0

