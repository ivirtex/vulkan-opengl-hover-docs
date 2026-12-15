[**VkPresentFrameTokenGGP**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentFrameTokenGGP.html) — The Google Games Platform frame token

When the `VK_GGP_frame_token` extension is enabled, a Google Games Platform frame token **can** be specified when presenting an image to a swapchain by adding a `VkPresentFrameTokenGGP` structure to the `pNext` chain of the `VkPresentInfoKHR` structure.

The `VkPresentFrameTokenGGP` structure is defined as:

```c
// Provided by VK_GGP_frame_token
typedef struct VkPresentFrameTokenGGP {
    VkStructureType sType;
    const void* pNext;
    GgpFrameToken frameToken;
} VkPresentFrameTokenGGP;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `frameToken` is the Google Games Platform frame token.

### Valid Usage

- `frameToken` **must** be a valid `GgpFrameToken`

## See Also

[VK\_GGP\_frame\_token](https://docs.vulkan.org/refpages/latest/refpages/source/VK_GGP_frame_token.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
