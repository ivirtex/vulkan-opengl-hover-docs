[**vkGetBufferCollectionPropertiesFUCHSIA**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetBufferCollectionPropertiesFUCHSIA.html) — Retrieve properties from a buffer collection

After constraints have been set on the buffer collection by calling [vkSetBufferCollectionImageConstraintsFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetBufferCollectionImageConstraintsFUCHSIA.html) or [vkSetBufferCollectionBufferConstraintsFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetBufferCollectionBufferConstraintsFUCHSIA.html), call `vkGetBufferCollectionPropertiesFUCHSIA` to retrieve the negotiated and finalized properties of the buffer collection.

The call to `vkGetBufferCollectionPropertiesFUCHSIA` is synchronous. It waits for the Sysmem format negotiation and buffer collection allocation to complete before returning.

```c
// Provided by VK_FUCHSIA_buffer_collection
VkResult vkGetBufferCollectionPropertiesFUCHSIA(
    VkDevice device,
    VkBufferCollectionFUCHSIA collection,
    VkBufferCollectionPropertiesFUCHSIA* pProperties);
```

## Parameters

- `device` is the logical device handle
- `collection` is the [VkBufferCollectionFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCollectionFUCHSIA.html) handle
- `pProperties` is a pointer to the retrieved [VkBufferCollectionPropertiesFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCollectionPropertiesFUCHSIA.html) struct

## Description

For image-based buffer collections, upon calling `vkGetBufferCollectionPropertiesFUCHSIA`, Sysmem will choose an element of the [VkImageConstraintsInfoFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageConstraintsInfoFUCHSIA.html)::`pFormatConstraints` established by the preceding call to [vkSetBufferCollectionImageConstraintsFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetBufferCollectionImageConstraintsFUCHSIA.html). The index of the element chosen is stored in and can be retrieved from [VkBufferCollectionPropertiesFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCollectionPropertiesFUCHSIA.html)::`createInfoIndex`.

For buffer-based buffer collections, a single [VkBufferCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateInfo.html) is specified as [VkBufferConstraintsInfoFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferConstraintsInfoFUCHSIA.html)::`createInfo`. [VkBufferCollectionPropertiesFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCollectionPropertiesFUCHSIA.html)::`createInfoIndex` will therefore always be zero.

`vkGetBufferCollectionPropertiesFUCHSIA` **may** fail if Sysmem is unable to resolve the constraints of all of the participants in the buffer collection. If that occurs, `vkGetBufferCollectionPropertiesFUCHSIA` will return [VK\_ERROR\_INITIALIZATION\_FAILED](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html).

### Valid Usage

- Prior to calling [vkGetBufferCollectionPropertiesFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetBufferCollectionPropertiesFUCHSIA.html), the constraints on the buffer collection **must** have been set by either [vkSetBufferCollectionImageConstraintsFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetBufferCollectionImageConstraintsFUCHSIA.html) or [vkSetBufferCollectionBufferConstraintsFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetBufferCollectionBufferConstraintsFUCHSIA.html)

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_INITIALIZATION_FAILED`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_FUCHSIA\_buffer\_collection](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FUCHSIA_buffer_collection.html), [VkBufferCollectionFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCollectionFUCHSIA.html), [VkBufferCollectionPropertiesFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCollectionPropertiesFUCHSIA.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)
