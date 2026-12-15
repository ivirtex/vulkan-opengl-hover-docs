[**VK_EXT_external_memory_acquire_unmodified**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_external_memory_acquire_unmodified.html) — device extension

## Description

A memory barrier **may** have a performance penalty when acquiring ownership of a subresource range from an external queue family. This extension provides API that **may** reduce the performance penalty if ownership of the subresource range was previously released to the external queue family and if the resource’s memory has remained unmodified between the release and acquire operations.

## New Structures

- Extending [VkBufferMemoryBarrier](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferMemoryBarrier.html), [VkBufferMemoryBarrier2](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferMemoryBarrier2.html), [VkImageMemoryBarrier](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageMemoryBarrier.html), [VkImageMemoryBarrier2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageMemoryBarrier2.html):

  - [VkExternalMemoryAcquireUnmodifiedEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryAcquireUnmodifiedEXT.html)

## New Enum Constants

- `VK_EXT_EXTERNAL_MEMORY_ACQUIRE_UNMODIFIED_EXTENSION_NAME`
- `VK_EXT_EXTERNAL_MEMORY_ACQUIRE_UNMODIFIED_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_EXTERNAL\_MEMORY\_ACQUIRE\_UNMODIFIED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
