[**vkSetBufferCollectionBufferConstraintsFUCHSIA**](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetBufferCollectionBufferConstraintsFUCHSIA.html) — Set buffer-based constraints for a buffer collection

To set the constraints on a [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html) buffer collection, call:

```c
// Provided by VK_FUCHSIA_buffer_collection
VkResult vkSetBufferCollectionBufferConstraintsFUCHSIA(
    VkDevice device,
    VkBufferCollectionFUCHSIA collection,
    const VkBufferConstraintsInfoFUCHSIA* pBufferConstraintsInfo);
```

## Parameters

- `device` is the logical device
- `collection` is the [VkBufferCollectionFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCollectionFUCHSIA.html) handle
- `pBufferConstraintsInfo` is a pointer to a [VkBufferConstraintsInfoFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferConstraintsInfoFUCHSIA.html) structure

## Description

`vkSetBufferCollectionBufferConstraintsFUCHSIA` **may** fail if the implementation does not support the constraints specified in the `bufferCollectionConstraints` structure. If that occurs, [vkSetBufferCollectionBufferConstraintsFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetBufferCollectionBufferConstraintsFUCHSIA.html) will return [VK\_ERROR\_FORMAT\_NOT\_SUPPORTED](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html).

### Valid Usage

- `vkSetBufferCollectionImageConstraintsFUCHSIA` or `vkSetBufferCollectionBufferConstraintsFUCHSIA` **must** not have already been called on `collection`

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_FORMAT_NOT_SUPPORTED`, `VK_ERROR_INITIALIZATION_FAILED`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_FUCHSIA\_buffer\_collection](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FUCHSIA_buffer_collection.html), [VkBufferCollectionFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCollectionFUCHSIA.html), [VkBufferConstraintsInfoFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferConstraintsInfoFUCHSIA.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)
