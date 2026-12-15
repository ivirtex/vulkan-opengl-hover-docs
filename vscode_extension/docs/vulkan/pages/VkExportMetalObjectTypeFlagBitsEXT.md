[**VkExportMetalObjectTypeFlagBitsEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalObjectTypeFlagBitsEXT.html) — Bitmask specifying Metal object types that can be exported from a Vulkan object

Bits which indicate the types of Metal objects that may be exported from a corresponding Vulkan object are:

```c
// Provided by VK_EXT_metal_objects
typedef enum VkExportMetalObjectTypeFlagBitsEXT {
    VK_EXPORT_METAL_OBJECT_TYPE_METAL_DEVICE_BIT_EXT = 0x00000001,
    VK_EXPORT_METAL_OBJECT_TYPE_METAL_COMMAND_QUEUE_BIT_EXT = 0x00000002,
    VK_EXPORT_METAL_OBJECT_TYPE_METAL_BUFFER_BIT_EXT = 0x00000004,
    VK_EXPORT_METAL_OBJECT_TYPE_METAL_TEXTURE_BIT_EXT = 0x00000008,
    VK_EXPORT_METAL_OBJECT_TYPE_METAL_IOSURFACE_BIT_EXT = 0x00000010,
    VK_EXPORT_METAL_OBJECT_TYPE_METAL_SHARED_EVENT_BIT_EXT = 0x00000020,
} VkExportMetalObjectTypeFlagBitsEXT;
```

## Description

- [VK\_EXPORT\_METAL\_OBJECT\_TYPE\_METAL\_DEVICE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalObjectTypeFlagBitsEXT.html) specifies that a Metal `MTLDevice` may be exported.
- [VK\_EXPORT\_METAL\_OBJECT\_TYPE\_METAL\_COMMAND\_QUEUE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalObjectTypeFlagBitsEXT.html) specifies that a Metal `MTLCommandQueue` may be exported.
- [VK\_EXPORT\_METAL\_OBJECT\_TYPE\_METAL\_BUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalObjectTypeFlagBitsEXT.html) specifies that a Metal `MTLBuffer` may be exported.
- [VK\_EXPORT\_METAL\_OBJECT\_TYPE\_METAL\_TEXTURE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalObjectTypeFlagBitsEXT.html) specifies that a Metal `MTLTexture` may be exported.
- [VK\_EXPORT\_METAL\_OBJECT\_TYPE\_METAL\_IOSURFACE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalObjectTypeFlagBitsEXT.html) specifies that a Metal `IOSurface` may be exported.
- [VK\_EXPORT\_METAL\_OBJECT\_TYPE\_METAL\_SHARED\_EVENT\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalObjectTypeFlagBitsEXT.html) specifies that a Metal `MTLSharedEvent` may be exported.

## See Also

[VK\_EXT\_metal\_objects](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_metal_objects.html), [VkExportMetalObjectCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalObjectCreateInfoEXT.html), [VkExportMetalObjectTypeFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalObjectTypeFlagsEXT.html)
