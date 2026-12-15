[**VkExportMetalObjectCreateInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalObjectCreateInfoEXT.html) — Structure that identifies the Metal objects that can be exported from Vulkan objects

To export Metal objects from Vulkan objects, the application **must** first indicate the intention to do so during the creation of the Vulkan object, by including one or more [VkExportMetalObjectCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalObjectCreateInfoEXT.html) structures in the `pNext` chain of the [VkInstanceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstanceCreateInfo.html), [VkMemoryAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateInfo.html), [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html), [VkImageViewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateInfo.html), [VkBufferViewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferViewCreateInfo.html), [VkSemaphoreCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreCreateInfo.html), or [VkEventCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkEventCreateInfo.html), in the corresponding Vulkan object creation command.

The `VkExportMetalObjectCreateInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_metal_objects
typedef struct VkExportMetalObjectCreateInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkExportMetalObjectTypeFlagBitsEXT exportObjectType;
} VkExportMetalObjectCreateInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `exportObjectType` is a [VkExportMetalObjectTypeFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalObjectTypeFlagBitsEXT.html) indicating the type of Metal object that the application may request to be exported from the Vulkan object.

## See Also

[VK\_EXT\_metal\_objects](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_metal_objects.html), [VkExportMetalObjectTypeFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalObjectTypeFlagBitsEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
