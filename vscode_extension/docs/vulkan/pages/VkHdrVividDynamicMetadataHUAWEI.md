[**VkHdrVividDynamicMetadataHUAWEI**](https://docs.vulkan.org/refpages/latest/refpages/source/VkHdrVividDynamicMetadataHUAWEI.html) — specify HDR Vivid dynamic metadata

When the [`hdrVivid`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-hdrVivid) feature is enabled, HDR Vivid dynamic metadata **can** be set to control the reproduction of content by including the `VkHdrVividDynamicMetadataHUAWEI` in the `pNext` chain of [VkHdrMetadataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkHdrMetadataEXT.html).

The `VkHdrVividDynamicMetadataHUAWEI` structure is defined as:

```c
// Provided by VK_HUAWEI_hdr_vivid
typedef struct VkHdrVividDynamicMetadataHUAWEI {
    VkStructureType sType;
    const void* pNext;
    size_t dynamicMetadataSize;
    const void* pDynamicMetadata;
} VkHdrVividDynamicMetadataHUAWEI;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `dynamicMetadataSize` is the size in bytes of the dynamic metadata.
- `pDynamicMetadata` is a pointer to the dynamic metadata.

## Description

> The HDR Vivid metadata is intended to be used as defined in the T/UWA 005.1-2022 specification. The validity and use of this data is outside the scope of Vulkan.

## See Also

[VK\_HUAWEI\_hdr\_vivid](https://docs.vulkan.org/refpages/latest/refpages/source/VK_HUAWEI_hdr_vivid.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
