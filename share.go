package shamir

func (s Share) String() string {
	return EncodeShare(s)
}
