[**VkImportMetalBufferInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportMetalBufferInfoEXT.html) — Structure that identifies a Metal MTLBuffer object to use when creating a VkDeviceMemory object.

To import a Metal `MTLBuffer` object to underlie a [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html) object, include a `VkImportMetalBufferInfoEXT` structure in the `pNext` chain of the [VkMemoryAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateInfo.html) structure in a [vkAllocateMemory](https://docs.vulkan.org/refpages/latest/refpages/source/vkAllocateMemory.html) command.

The `VkImportMetalBufferInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_metal_objects
typedef struct VkImportMetalBufferInfoEXT {
    VkStructureType sType;
    const void* pNext;
    MTLBuffer_id mtlBuffer;
} VkImportMetalBufferInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `mtlBuffer` is the Metal `id<MTLBuffer>` object that is to underlie the [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html).

## Description

The application **must** ensure that the configuration of the `id<MTLBuffer>` object is compatible with the configuration of the [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html). Failure to do so results in undefined behavior.

## See Also

[VK\_EXT\_metal\_objects](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_metal_objects.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
