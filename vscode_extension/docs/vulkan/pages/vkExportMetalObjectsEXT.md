[**vkExportMetalObjectsEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkExportMetalObjectsEXT.html) — Export Metal objects from the corresponding Vulkan objects

To export Metal objects that underlie Vulkan objects, call:

```c
// Provided by VK_EXT_metal_objects
void vkExportMetalObjectsEXT(
    VkDevice device,
    VkExportMetalObjectsInfoEXT* pMetalObjectsInfo);
```

## Parameters

- `device` is the device that created the Vulkan objects.
- `pMetalObjectsInfo` is a pointer to a [VkExportMetalObjectsInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalObjectsInfoEXT.html) structure whose `pNext` chain contains structures, each identifying a Vulkan object and providing a pointer through which the Metal object will be returned.

## See Also

[VK\_EXT\_metal\_objects](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_metal_objects.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkExportMetalObjectsInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalObjectsInfoEXT.html)
