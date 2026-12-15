[**VkCooperativeMatrixFlagBitsEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeMatrixFlagBitsEXT.html) — Bitmask specifying which class of cooperative matrix properties to query

Bits which **can** be set in [VkPhysicalDeviceCooperativeMatrixInfo2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceCooperativeMatrixInfo2EXT.html)::`flags` to select the class of cooperative matrix properties being queried are:

```c
// Provided by VK_EXT_cooperative_matrix_maintenance1
typedef enum VkCooperativeMatrixFlagBitsEXT {
  // Provided by VK_EXT_cooperative_matrix_maintenance1
    VK_COOPERATIVE_MATRIX_SATURATING_ACCUMULATION_BIT_EXT = 0x00000001,
} VkCooperativeMatrixFlagBitsEXT;
```

## Description

- [VK\_COOPERATIVE\_MATRIX\_SATURATING\_ACCUMULATION\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeMatrixFlagBitsEXT.html) specifies that the query returns properties for which the shader **must** use the `SaturatingAccumulation` operand on `OpCooperativeMatrixMulAddKHR`. If this bit is not set, the query returns properties for which the shader **must** not use the `SaturatingAccumulation` operand on `OpCooperativeMatrixMulAddKHR`.

## See Also

[VK\_EXT\_cooperative\_matrix\_maintenance1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_cooperative_matrix_maintenance1.html), [VkCooperativeMatrixFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeMatrixFlagsEXT.html)
