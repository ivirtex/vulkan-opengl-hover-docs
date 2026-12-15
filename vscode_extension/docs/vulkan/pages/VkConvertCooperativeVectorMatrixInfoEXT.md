[**VkConvertCooperativeVectorMatrixInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkConvertCooperativeVectorMatrixInfoEXT.html) — Structure specifying a request to convert the layout and type of a cooperative vector matrix

Each `VkConvertCooperativeVectorMatrixInfoEXT` structure describes a request to convert the layout and type of a cooperative vector matrix.

The `VkConvertCooperativeVectorMatrixInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_cooperative_vector
typedef struct VkConvertCooperativeVectorMatrixInfoEXT {
    VkStructureType sType;
    const void* pNext;
    size_t srcSize;
    VkDeviceOrHostAddressConstKHR srcData;
    size_t* pDstSize;
    VkDeviceOrHostAddressKHR dstData;
    VkComponentTypeKHR srcComponentType;
    VkComponentTypeKHR dstComponentType;
    uint32_t numRows;
    uint32_t numColumns;
    VkCooperativeVectorMatrixLayoutEXT srcLayout;
    size_t srcStride;
    VkCooperativeVectorMatrixLayoutEXT dstLayout;
    size_t dstStride;
} VkConvertCooperativeVectorMatrixInfoEXT;
```

```c
// Provided by VK_NV_cooperative_vector
// Equivalent to VkConvertCooperativeVectorMatrixInfoEXT
typedef VkConvertCooperativeVectorMatrixInfoEXT VkConvertCooperativeVectorMatrixInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `srcSize` is the length in bytes of `srcData`.
- `srcData` is either `NULL` or a pointer to the source data in the source layout.
- `pDstSize` is a pointer to an integer related to the number of bytes required or requested to convert.
- `dstData` is either `NULL` or a pointer to the destination data in the destination layout.
- `srcComponentType` is the type of a source matrix element.
- `dstComponentType` is the type of a destination matrix element.
- `numRows` is the number of rows in the matrix.
- `numColumns` is the number of columns in the matrix.
- `srcLayout` is the layout of the source matrix.
- `srcStride` is the number of bytes between a consecutive row or column (depending on `srcLayout`) of the source matrix, if it is row-major or column-major.
- `dstLayout` is the layout the matrix is converted to.
- `dstStride` is the number of bytes between a consecutive row or column (depending on `dstLayout`) of the destination matrix, if it is row-major or column-major.

## Description

When called from [vkCmdConvertCooperativeVectorMatrixEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdConvertCooperativeVectorMatrixEXT.html), the `deviceAddress` members of `srcData` and `dstData` are used. When called from [vkConvertCooperativeVectorMatrixEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkConvertCooperativeVectorMatrixEXT.html), the `hostAddress` members of `srcData` and `dstData` are used.

For each of the source and destination matrix, if the layout is not either [VK\_COOPERATIVE\_VECTOR\_MATRIX\_LAYOUT\_ROW\_MAJOR\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeVectorMatrixLayoutNV.html) or [VK\_COOPERATIVE\_VECTOR\_MATRIX\_LAYOUT\_COLUMN\_MAJOR\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeVectorMatrixLayoutNV.html), then the corresponding stride parameter is ignored.

The size of the destination is only a function of the destination layout information, and does not depend on the source layout information.

Conversion **can** be used to convert between [VK\_COMPONENT\_TYPE\_FLOAT32\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html) or [VK\_COMPONENT\_TYPE\_FLOAT16\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html) and any supported lower-precision floating-point type. In this case, the conversion uses round-to-nearest-even rounding.

### Valid Usage

- If `srcLayout` is row-major or column-major, then `srcStride` **must** be greater than or equal to the length of a row/column, and a multiple of the element size
- If `dstLayout` is row-major or column-major, then `dstStride` **must** be greater than or equal to the length of a row/column, and a multiple of the element size
- If `srcComponentType` is not a supported [VkCooperativeVectorPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeVectorPropertiesEXT.html)::`matrixInterpretation` value as reported by [vkGetPhysicalDeviceCooperativeVectorPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceCooperativeVectorPropertiesEXT.html), then `srcComponentType` **must** be [VK\_COMPONENT\_TYPE\_FLOAT32\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html)
- If `dstComponentType` is not a supported [VkCooperativeVectorPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeVectorPropertiesEXT.html)::`matrixInterpretation` value as reported by [vkGetPhysicalDeviceCooperativeVectorPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceCooperativeVectorPropertiesEXT.html), then `dstComponentType` **must** be [VK\_COMPONENT\_TYPE\_FLOAT32\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html)
- If `srcComponentType` and `dstComponentType` are not equal, then one **must** be [VK\_COMPONENT\_TYPE\_FLOAT32\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html) or [VK\_COMPONENT\_TYPE\_FLOAT16\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html) and the other **must** be a lower-precision floating-point type
- If `dstComponentType` is [VK\_COMPONENT\_TYPE\_FLOAT8\_E4M3\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html) or [VK\_COMPONENT\_TYPE\_FLOAT8\_E5M2\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html), then `dstLayout` **must** be [VK\_COOPERATIVE\_VECTOR\_MATRIX\_LAYOUT\_INFERENCING\_OPTIMAL\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeVectorMatrixLayoutNV.html) or [VK\_COOPERATIVE\_VECTOR\_MATRIX\_LAYOUT\_TRAINING\_OPTIMAL\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeVectorMatrixLayoutNV.html)
