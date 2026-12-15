[**VkDataGraphTOSANameQualityARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphTOSANameQualityARM.html) — Structure describing the name and quality level of a TOSA profile or extension

The `VkDataGraphTOSANameQualityARM` structure is defined as:

```c
// Provided by VK_ARM_data_graph_instruction_set_tosa
typedef struct VkDataGraphTOSANameQualityARM {
    char name[VK_MAX_DATA_GRAPH_TOSA_NAME_SIZE_ARM];
    VkDataGraphTOSAQualityFlagsARM qualityFlags;
} VkDataGraphTOSANameQualityARM;
```

## Members

- `name` is a pointer to a null-terminated UTF-8 string specifying the name of the TOSA profile or extension.
- `qualityLevel` is a [VkDataGraphTOSAQualityFlagsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphTOSAQualityFlagsARM.html) describing the quality of the support for the TOSA profile or extension.

## See Also

[VK\_ARM\_data\_graph\_instruction\_set\_tosa](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph_instruction_set_tosa.html), [VkDataGraphTOSAQualityFlagsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphTOSAQualityFlagsARM.html), [VkQueueFamilyDataGraphTOSAPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyDataGraphTOSAPropertiesARM.html)
