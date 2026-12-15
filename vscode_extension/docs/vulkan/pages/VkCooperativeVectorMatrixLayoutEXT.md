[**VkCooperativeVectorMatrixLayoutEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeVectorMatrixLayoutEXT.html) — Specify cooperative vector matrix layout

Possible values for [VkCooperativeVectorMatrixLayoutEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeVectorMatrixLayoutEXT.html) include:

```c
// Provided by VK_EXT_cooperative_vector
typedef enum VkCooperativeVectorMatrixLayoutEXT {
    VK_COOPERATIVE_VECTOR_MATRIX_LAYOUT_ROW_MAJOR_EXT = 0,
    VK_COOPERATIVE_VECTOR_MATRIX_LAYOUT_COLUMN_MAJOR_EXT = 1,
    VK_COOPERATIVE_VECTOR_MATRIX_LAYOUT_INFERENCING_OPTIMAL_EXT = 2,
    VK_COOPERATIVE_VECTOR_MATRIX_LAYOUT_TRAINING_OPTIMAL_EXT = 3,
  // Provided by VK_NV_cooperative_vector
    VK_COOPERATIVE_VECTOR_MATRIX_LAYOUT_ROW_MAJOR_NV = VK_COOPERATIVE_VECTOR_MATRIX_LAYOUT_ROW_MAJOR_EXT,
  // Provided by VK_NV_cooperative_vector
    VK_COOPERATIVE_VECTOR_MATRIX_LAYOUT_COLUMN_MAJOR_NV = VK_COOPERATIVE_VECTOR_MATRIX_LAYOUT_COLUMN_MAJOR_EXT,
  // Provided by VK_NV_cooperative_vector
    VK_COOPERATIVE_VECTOR_MATRIX_LAYOUT_INFERENCING_OPTIMAL_NV = VK_COOPERATIVE_VECTOR_MATRIX_LAYOUT_INFERENCING_OPTIMAL_EXT,
  // Provided by VK_NV_cooperative_vector
    VK_COOPERATIVE_VECTOR_MATRIX_LAYOUT_TRAINING_OPTIMAL_NV = VK_COOPERATIVE_VECTOR_MATRIX_LAYOUT_TRAINING_OPTIMAL_EXT,
} VkCooperativeVectorMatrixLayoutEXT;
```

```c
// Provided by VK_NV_cooperative_vector
// Equivalent to VkCooperativeVectorMatrixLayoutEXT
typedef VkCooperativeVectorMatrixLayoutEXT VkCooperativeVectorMatrixLayoutNV;
```

## Description

- [VK\_COOPERATIVE\_VECTOR\_MATRIX\_LAYOUT\_ROW\_MAJOR\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeVectorMatrixLayoutNV.html) corresponds to SPIR-V `RowMajorEXT` layout.
- [VK\_COOPERATIVE\_VECTOR\_MATRIX\_LAYOUT\_COLUMN\_MAJOR\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeVectorMatrixLayoutNV.html) corresponds to SPIR-V `ColumnMajorEXT` layout.
- [VK\_COOPERATIVE\_VECTOR\_MATRIX\_LAYOUT\_INFERENCING\_OPTIMAL\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeVectorMatrixLayoutNV.html) corresponds to SPIR-V `InferencingOptimalEXT` layout.
- [VK\_COOPERATIVE\_VECTOR\_MATRIX\_LAYOUT\_TRAINING\_OPTIMAL\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeVectorMatrixLayoutNV.html) corresponds to SPIR-V `TrainingOptimalEXT` layout.

All enum values match the corresponding SPIR-V value.

Row-major layout has elements of each row stored consecutively in memory, with a controllable stride from the start of one row to the start of the next row. Column-major layout has elements of each column stored consecutively in memory, with a controllable stride from the start of one column to the start of the next column. Inferencing-optimal and Training-optimal layouts are implementation-dependent, and the application **can** convert a matrix to those layouts using [vkConvertCooperativeVectorMatrixEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkConvertCooperativeVectorMatrixEXT.html) or [vkCmdConvertCooperativeVectorMatrixEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdConvertCooperativeVectorMatrixEXT.html). Training-optimal layout with [VK\_COMPONENT\_TYPE\_FLOAT16\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html) or [VK\_COMPONENT\_TYPE\_FLOAT32\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html) type has the additional guarantee that the application **can** reinterpret the data as an array of elements and perform element-wise operations on the data, and finite values in any padding elements do not affect the result of a matrix-vector multiply (inf/NaN values **may** still cause NaN values in the result).

## See Also

[VK\_EXT\_cooperative\_vector](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_cooperative_vector.html), [VK\_NV\_cooperative\_vector](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cooperative_vector.html), [VkConvertCooperativeVectorMatrixInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkConvertCooperativeVectorMatrixInfoEXT.html)
