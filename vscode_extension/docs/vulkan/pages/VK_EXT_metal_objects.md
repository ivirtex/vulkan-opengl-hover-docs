[**VK_EXT_metal_objects**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_metal_objects.html) — device extension

## Description

In a Vulkan implementation that is layered on top of Metal on Apple device platforms, this extension provides the ability to import and export the underlying Metal objects associated with specific Vulkan objects.

As detailed in the [extension proposal document](https://github.com/KhronosGroup/Vulkan-Docs/tree/main/proposals/VK_EXT_metal_objects.adoc), this extension adds one new Vulkan command, [vkExportMetalObjectsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkExportMetalObjectsEXT.html), to export underlying Metal objects from Vulkan objects, and supports importing the appropriate existing Metal objects when creating Vulkan objects of types [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html), [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html), [VkSemaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphore.html), and [VkEvent](https://docs.vulkan.org/refpages/latest/refpages/source/VkEvent.html),

The intent is that this extension will be advertised and supported only on implementations that are layered on top of Metal on Apple device platforms.

## New Base Types

- [IOSurfaceRef](https://docs.vulkan.org/refpages/latest/refpages/source/IOSurfaceRef.html)
- [MTLBuffer\_id](https://docs.vulkan.org/refpages/latest/refpages/source/MTLBuffer_id.html)
- [MTLCommandQueue\_id](https://docs.vulkan.org/refpages/latest/refpages/source/MTLCommandQueue_id.html)
- [MTLDevice\_id](https://docs.vulkan.org/refpages/latest/refpages/source/MTLDevice_id.html)
- [MTLSharedEvent\_id](https://docs.vulkan.org/refpages/latest/refpages/source/MTLSharedEvent_id.html)
- [MTLTexture\_id](https://docs.vulkan.org/refpages/latest/refpages/source/MTLTexture_id.html)

## New Commands

- [vkExportMetalObjectsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkExportMetalObjectsEXT.html)

## New Structures

- [VkExportMetalObjectsInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalObjectsInfoEXT.html)
- Extending [VkExportMetalObjectsInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalObjectsInfoEXT.html):

  - [VkExportMetalBufferInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalBufferInfoEXT.html)
  - [VkExportMetalCommandQueueInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalCommandQueueInfoEXT.html)
  - [VkExportMetalDeviceInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalDeviceInfoEXT.html)
  - [VkExportMetalIOSurfaceInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalIOSurfaceInfoEXT.html)
  - [VkExportMetalSharedEventInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalSharedEventInfoEXT.html)
  - [VkExportMetalTextureInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalTextureInfoEXT.html)
- Extending [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html):

  - [VkImportMetalIOSurfaceInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportMetalIOSurfaceInfoEXT.html)
  - [VkImportMetalTextureInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportMetalTextureInfoEXT.html)
- Extending [VkInstanceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstanceCreateInfo.html), [VkMemoryAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateInfo.html), [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html), [VkImageViewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateInfo.html), [VkBufferViewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferViewCreateInfo.html), [VkSemaphoreCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreCreateInfo.html), [VkEventCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkEventCreateInfo.html):

  - [VkExportMetalObjectCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalObjectCreateInfoEXT.html)
- Extending [VkMemoryAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateInfo.html):

  - [VkImportMetalBufferInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportMetalBufferInfoEXT.html)
- Extending [VkSemaphoreCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreCreateInfo.html), [VkEventCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkEventCreateInfo.html):

  - [VkImportMetalSharedEventInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportMetalSharedEventInfoEXT.html)

## New Enums

- [VkExportMetalObjectTypeFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalObjectTypeFlagBitsEXT.html)

## New Bitmasks

- [VkExportMetalObjectTypeFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalObjectTypeFlagsEXT.html)

## New Enum Constants

- `VK_EXT_METAL_OBJECTS_EXTENSION_NAME`
- `VK_EXT_METAL_OBJECTS_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_EXPORT\_METAL\_BUFFER\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_EXPORT\_METAL\_COMMAND\_QUEUE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_EXPORT\_METAL\_DEVICE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_EXPORT\_METAL\_IO\_SURFACE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_EXPORT\_METAL\_OBJECTS\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_EXPORT\_METAL\_OBJECT\_CREATE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_EXPORT\_METAL\_SHARED\_EVENT\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_EXPORT\_METAL\_TEXTURE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMPORT\_METAL\_BUFFER\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMPORT\_METAL\_IO\_SURFACE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMPORT\_METAL\_SHARED\_EVENT\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMPORT\_METAL\_TEXTURE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
