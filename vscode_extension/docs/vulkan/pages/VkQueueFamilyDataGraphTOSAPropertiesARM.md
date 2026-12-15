[**VkQueueFamilyDataGraphTOSAPropertiesARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyDataGraphTOSAPropertiesARM.html) — Structure describing the TOSA properties of a processing engine and operation set for a specific queue family of a physical device

The `VkQueueFamilyDataGraphTOSAPropertiesARM` structure is defined as:

```c
// Provided by VK_ARM_data_graph_instruction_set_tosa
typedef struct VkQueueFamilyDataGraphTOSAPropertiesARM {
    VkStructureType sType;
    void* pNext;
    uint32_t profileCount;
    const VkDataGraphTOSANameQualityARM* pProfiles;
    uint32_t extensionCount;
    const VkDataGraphTOSANameQualityARM* pExtensions;
    VkDataGraphTOSALevelARM level;
} VkQueueFamilyDataGraphTOSAPropertiesARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `profileCount` is the length of the `pProfiles` array.
- `pProfiles` is a pointer to an array of [VkDataGraphTOSANameQualityARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphTOSANameQualityARM.html) structures describing the TOSA profiles supported.
- `extensionCount` is the length of the `pExtensions` array.
- `pExtensions` is a pointer to an array of [VkDataGraphTOSANameQualityARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphTOSANameQualityARM.html) structures describing the TOSA extensions supported.
- `level` is a [VkDataGraphTOSALevelARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphTOSALevelARM.html) describing the TOSA level supported.

## See Also

[VK\_ARM\_data\_graph\_instruction\_set\_tosa](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph_instruction_set_tosa.html), [VkDataGraphTOSALevelARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphTOSALevelARM.html), [VkDataGraphTOSANameQualityARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphTOSANameQualityARM.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
