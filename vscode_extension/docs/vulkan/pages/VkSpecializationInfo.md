[**VkSpecializationInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSpecializationInfo.html) — Structure specifying specialization information

The `VkSpecializationInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkSpecializationInfo {
    uint32_t mapEntryCount;
    const VkSpecializationMapEntry* pMapEntries;
    size_t dataSize;
    const void* pData;
} VkSpecializationInfo;
```

## Members

- `mapEntryCount` is the number of entries in the `pMapEntries` array.
- `pMapEntries` is a pointer to an array of `VkSpecializationMapEntry` structures, which map constant IDs to offsets in `pData`.
- `dataSize` is the byte size of the `pData` buffer.
- `pData` contains the actual constant values to specialize with.

### Valid Usage

- The `offset` member of each element of `pMapEntries` **must** be less than `dataSize`
- The `size` member of each element of `pMapEntries` **must** be less than or equal to `dataSize` minus `offset`
- The `constantID` value of each element of `pMapEntries` **must** be unique within `pMapEntries`

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDataGraphPipelineShaderModuleCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineShaderModuleCreateInfoARM.html), [VkPipelineShaderStageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineShaderStageCreateInfo.html), [VkShaderCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCreateInfoEXT.html), [VkSpecializationMapEntry](https://docs.vulkan.org/refpages/latest/refpages/source/VkSpecializationMapEntry.html)
