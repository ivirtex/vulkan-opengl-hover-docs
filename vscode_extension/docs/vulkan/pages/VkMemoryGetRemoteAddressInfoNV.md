[**VkMemoryGetRemoteAddressInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryGetRemoteAddressInfoNV.html) — Structure describing a remote accessible address export operation

The `VkMemoryGetRemoteAddressInfoNV` structure is defined as:

```c
// Provided by VK_NV_external_memory_rdma
typedef struct VkMemoryGetRemoteAddressInfoNV {
    VkStructureType sType;
    const void* pNext;
    VkDeviceMemory memory;
    VkExternalMemoryHandleTypeFlagBits handleType;
} VkMemoryGetRemoteAddressInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `memory` is the memory object from which the remote accessible address will be exported.
- `handleType` is the type of handle requested.

### Valid Usage

- `handleType` **must** have been included in [VkExportMemoryAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMemoryAllocateInfo.html)::`handleTypes` when `memory` was created

## See Also

[VK\_NV\_external\_memory\_rdma](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_external_memory_rdma.html), [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html), [VkExternalMemoryHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBits.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetMemoryRemoteAddressNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetMemoryRemoteAddressNV.html)
