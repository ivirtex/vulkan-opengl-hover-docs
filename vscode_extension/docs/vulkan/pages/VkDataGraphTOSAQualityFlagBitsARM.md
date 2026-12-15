[**VkDataGraphTOSAQualityFlagBitsARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphTOSAQualityFlagBitsARM.html) — Bits specifying quality properties for a TOSA profile or extension

Bits which **can** be set in [VkDataGraphTOSANameQualityARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphTOSANameQualityARM.html)::`qualityLevel`, describing the quality of a TOSA profile or extension, are:

```c
// Provided by VK_ARM_data_graph_instruction_set_tosa
typedef enum VkDataGraphTOSAQualityFlagBitsARM {
    VK_DATA_GRAPH_TOSA_QUALITY_ACCELERATED_ARM = 0x00000001,
    VK_DATA_GRAPH_TOSA_QUALITY_CONFORMANT_ARM = 0x00000002,
    VK_DATA_GRAPH_TOSA_QUALITY_EXPERIMENTAL_ARM = 0x00000004,
    VK_DATA_GRAPH_TOSA_QUALITY_DEPRECATED_ARM = 0x00000008,
} VkDataGraphTOSAQualityFlagBitsARM;
```

## Description

- [VK\_DATA\_GRAPH\_TOSA\_QUALITY\_ACCELERATED\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphTOSAQualityFlagBitsARM.html) specifies that the implementation of the TOSA profile or extension is accelerated.
- [VK\_DATA\_GRAPH\_TOSA\_QUALITY\_CONFORMANT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphTOSAQualityFlagBitsARM.html) specifies that the implementation of the TOSA profile or extension is conformant.
- [VK\_DATA\_GRAPH\_TOSA\_QUALITY\_EXPERIMENTAL\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphTOSAQualityFlagBitsARM.html) specifies that the TOSA profile or extension is experimental.
- [VK\_DATA\_GRAPH\_TOSA\_QUALITY\_DEPRECATED\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphTOSAQualityFlagBitsARM.html) specifies that the TOSA profile or extension is deprecated.

## See Also

[VK\_ARM\_data\_graph\_instruction\_set\_tosa](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph_instruction_set_tosa.html), [VkDataGraphTOSAQualityFlagsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphTOSAQualityFlagsARM.html)
