[**VkExternalFormatOHOS**](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFormatOHOS.html) — Structure containing an Open Harmony OS hardware buffer external format

The `VkExternalFormatOHOS` structure is defined as:

```c
// Provided by VK_OHOS_external_memory
typedef struct VkExternalFormatOHOS {
    VkStructureType sType;
    void* pNext;
    uint64_t externalFormat;
} VkExternalFormatOHOS;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `externalFormat` is an implementation-defined identifier for the external format.

## Description

To obtain additional formats that are not provided by [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) for an Open Harmony OS hardware buffer, this structure should be included in the `pNext` chain of another structure. The return value of `externalFormat` indicates whether an additional format exists. If zero is returned, then no external format is used and other format information should be used for implementations, and this is also true if this structure is not present.

## See Also

[VK\_OHOS\_external\_memory](https://docs.vulkan.org/refpages/latest/refpages/source/VK_OHOS_external_memory.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
