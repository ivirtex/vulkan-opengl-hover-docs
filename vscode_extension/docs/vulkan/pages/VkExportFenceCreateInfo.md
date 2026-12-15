[**VkExportFenceCreateInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportFenceCreateInfo.html) — Structure specifying handle types that can be exported from a fence

To create a fence whose payload **can** be exported to external handles, add a [VkExportFenceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportFenceCreateInfo.html) structure to the `pNext` chain of the [VkFenceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkFenceCreateInfo.html) structure. The `VkExportFenceCreateInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_1
typedef struct VkExportFenceCreateInfo {
    VkStructureType sType;
    const void* pNext;
    VkExternalFenceHandleTypeFlags handleTypes;
} VkExportFenceCreateInfo;
```

```c
// Provided by VK_KHR_external_fence
// Equivalent to VkExportFenceCreateInfo
typedef VkExportFenceCreateInfo VkExportFenceCreateInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `handleTypes` is a bitmask of [VkExternalFenceHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceHandleTypeFlagBits.html) specifying one or more fence handle types the application **can** export from the resulting fence. The application **can** request multiple handle types for the same fence.

### Valid Usage

- The bits in `handleTypes` **must** be supported and compatible, as reported by [VkExternalFenceProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceProperties.html)

## See Also

[VK\_KHR\_external\_fence](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_fence.html), [VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html), [VkExternalFenceHandleTypeFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceHandleTypeFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
